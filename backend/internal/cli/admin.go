package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"gorm.io/gorm"

	"github.com/privinux/privinux/backend/internal/auth"
	"github.com/privinux/privinux/backend/internal/config"
	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
)

const (
	// minPasswordLength is enforced for accounts created from the command line, which are
	// often the first administrator.
	minPasswordLength = 12
	// maxPasswordBytes is bcrypt's limit. A longer password cannot be hashed in full.
	maxPasswordBytes = 72
)

var errUserExists = errors.New("a user with that username or email already exists")

// newUser is a request to create an account.
type newUser struct {
	Username string
	Email    string
	Password string
	Admin    bool // also grant the admin role
}

// validate checks the request before anything touches the database.
func (u newUser) validate() error {
	if strings.TrimSpace(u.Username) == "" {
		return errors.New("the username must not be empty")
	}
	email := strings.TrimSpace(u.Email)
	if at := strings.Index(email, "@"); at <= 0 || at == len(email)-1 {
		return errors.New("the email address must look like name@example.com")
	}
	switch {
	case u.Password == "":
		return errors.New("the password must not be empty")
	case len(u.Password) < minPasswordLength:
		return fmt.Errorf("the password must be at least %d characters", minPasswordLength)
	case len(u.Password) > maxPasswordBytes:
		return fmt.Errorf("the password must be at most %d bytes", maxPasswordBytes)
	}
	return nil
}

// createUser creates the account in one transaction: the user, the admin role if it does not
// exist yet and the assignment (with --admin), and an audit entry. Either all of it is saved
// or none of it is, so a failed request leaves no half-made admin behind.
func createUser(gdb *gorm.DB, in newUser) (models.User, error) {
	in.Username = strings.TrimSpace(in.Username)
	in.Email = strings.TrimSpace(in.Email)
	if err := in.validate(); err != nil {
		return models.User{}, err
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return models.User{}, fmt.Errorf("hashing the password: %w", err)
	}
	user := models.User{Username: in.Username, Email: in.Email, Password: hash}

	err = gdb.Transaction(func(tx *gorm.DB) error {
		// Soft-deleted users still hold their unique username and email, so count them too.
		var taken int64
		if err := tx.Unscoped().Model(&models.User{}).Where("username = ? OR email = ?", in.Username, in.Email).Count(&taken).Error; err != nil {
			return err
		}
		if taken > 0 {
			return errUserExists
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		if in.Admin {
			var role models.Role
			if err := tx.Where(models.Role{Name: models.AdminRoleName}).
				Attrs(models.Role{Description: "Administrators"}).
				FirstOrCreate(&role).Error; err != nil {
				return err
			}
			if err := tx.Model(&user).Association("Roles").Append(&role); err != nil {
				return err
			}
		}
		return tx.Create(&models.AuditLog{
			UserID:    user.ID,
			Action:    "admin_create_user",
			Resource:  "user",
			IPAddress: "cli",
			Details:   fmt.Sprintf("User %q created from the command line (admin: %t)", user.Username, in.Admin),
			Timestamp: time.Now(),
		}).Error
	})
	if err != nil {
		return models.User{}, err
	}
	return user, nil
}

// readPassword reads one line from r. Only the line ending is removed, because spaces can be
// part of a password.
func readPassword(r io.Reader) (string, error) {
	line, err := bufio.NewReader(r).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("reading the password from standard input: %w", err)
	}
	line = strings.TrimRight(line, "\r\n")
	if line == "" {
		return "", errors.New("no password was provided on standard input")
	}
	return line, nil
}

var adminCmd = &cobra.Command{
	Use:   "admin",
	Short: "Administration commands",
}

var (
	createUserAdmin         bool
	createUserPasswordStdin bool
)

var createUserCmd = &cobra.Command{
	Use:   "create-user <username> <email>",
	Short: "Create a user, optionally with the admin role",
	Long: `Create a user in the Privinux database. Use --admin to create the first administrator.

The password is read from standard input, never from the command line, because command-line
arguments are visible to other users on the machine and are kept in shell history:

  read -rs PASSWORD && printf '%s\n' "$PASSWORD" | privinux admin create-user alice alice@example.com --admin --password-stdin

The database is selected with DATABASE_URL, exactly as for "privinux serve".`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		if !createUserPasswordStdin {
			return errors.New("the password must be supplied on standard input: pass --password-stdin and pipe the password in (see --help)")
		}
		password, err := readPassword(cmd.InOrStdin())
		if err != nil {
			return err
		}
		in := newUser{Username: args[0], Email: args[1], Password: password, Admin: createUserAdmin}
		if err := in.validate(); err != nil {
			return err
		}

		cfg := config.Load()
		db.InitDB(cfg.DatabaseURL)
		user, err := createUser(db.DB, in)
		if err != nil {
			return err
		}
		role := "no roles"
		if in.Admin {
			role = "the " + models.AdminRoleName + " role"
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Created user %s (%s) with %s\n", user.Username, user.Email, role)
		return nil
	},
}

func init() {
	createUserCmd.Flags().BoolVar(&createUserAdmin, "admin", false, "grant the "+models.AdminRoleName+" role")
	createUserCmd.Flags().BoolVar(&createUserPasswordStdin, "password-stdin", false, "read the password from standard input")
	adminCmd.AddCommand(createUserCmd)
	rootCmd.AddCommand(adminCmd)
}
