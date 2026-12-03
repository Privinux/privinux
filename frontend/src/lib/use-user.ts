import { useOutletContext } from "react-router";
import type { Profile } from "~/lib/api";

/** The signed-in user, provided by the console layout. Only valid inside console routes. */
export function useUser(): Profile {
  return useOutletContext<Profile>();
}
