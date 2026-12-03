const OAUTH_ERROR_MESSAGES = {
  google_not_configured:
    'Google Sign-In is not configured yet. Add GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET to your backend .env file.',
  cancelled: 'Google sign-in was cancelled. You can try again or sign in with your email.',
  invalid_state: 'Security verification failed (invalid OAuth state). Please try signing in again.',
  expired_token: 'Your Google sign-in token expired. Please try again.',
  unverified_email: 'Your Google account must have a verified email address to sign in.',
  invalid_token: 'Could not verify your Google identity token. Please try again.',
  database_unavailable: 'Database is currently unavailable. Ensure MongoDB is running and try again.',
  oauth_failed: 'Google authentication could not be completed. Please try again.',
}

export function getOAuthErrorMessage(code) {
  if (!code) return ''
  return OAUTH_ERROR_MESSAGES[code] || OAUTH_ERROR_MESSAGES.oauth_failed
}
