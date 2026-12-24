const key = "whetstone-token";

// The token lives in localStorage, which can be missing or throw in a private window, so a failure
// reads as no token and the page asks again.

/** Returns the saved token, or "" when there is none. */
export function loadToken(): string {
  try {
    return localStorage.getItem(key) ?? "";
  } catch {
    return "";
  }
}

/** Saves the token for the next visit. */
export function saveToken(token: string): void {
  try {
    localStorage.setItem(key, token);
  } catch {
    // The token still works for this visit.
  }
}

/** Forgets the saved token. */
export function clearToken(): void {
  try {
    localStorage.removeItem(key);
  } catch {
    // Nothing was saved.
  }
}
