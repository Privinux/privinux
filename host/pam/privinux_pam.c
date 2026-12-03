#include <security/pam_appl.h>
#include <security/pam_ext.h>
#include <security/pam_modules.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <curl/curl.h>

// Callback for curl response
size_t write_callback(void *ptr, size_t size, size_t nmemb, void *data) {
    // Simple check for success
    if (strstr((char*)ptr, "token")) {
        return size * nmemb;
    }
    return 0;
}

int authenticate_with_privinux(const char *username, const char *password) {
    CURL *curl;
    CURLcode res;
    char post_data[256];
    snprintf(post_data, sizeof(post_data), "{\"username\":\"%s\",\"password\":\"%s\"}", username, password);

    curl = curl_easy_init();
    if (curl) {
        curl_easy_setopt(curl, CURLOPT_URL, "http://localhost:8080/login");
        curl_easy_setopt(curl, CURLOPT_POSTFIELDS, post_data);
        curl_easy_setopt(curl, CURLOPT_WRITEFUNCTION, write_callback);
        res = curl_easy_perform(curl);
        curl_easy_cleanup(curl);
        if (res == CURLE_OK) {
            return PAM_SUCCESS;
        }
    }
    return PAM_AUTH_ERR;
}

PAM_EXTERN int pam_sm_authenticate(pam_handle_t *pamh, int flags, int argc, const char **argv) {
    const char *username;
    const char *password;

    if (pam_get_user(pamh, &username, NULL) != PAM_SUCCESS) {
        return PAM_USER_UNKNOWN;
    }

    if (pam_get_authtok(pamh, PAM_AUTHTOK, &password, NULL) != PAM_SUCCESS) {
        return PAM_AUTH_ERR;
    }

    return authenticate_with_privinux(username, password);
}

PAM_EXTERN int pam_sm_setcred(pam_handle_t *pamh, int flags, int argc, const char **argv) {
    return PAM_SUCCESS;
}