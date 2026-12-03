import axios from 'axios'

const apiBaseUrl = import.meta.env.VITE_API_BASE_URL || '/api/v1'

export const apiClient = axios.create({
  baseURL: apiBaseUrl,
  timeout: 15000,
  withCredentials: true,
  headers: {
    'Content-Type': 'application/json',
  },
})

let unauthorizedHandler = null

/**
 * Registers a callback invoked when a protected request receives HTTP 401.
 */
export function registerUnauthorizedHandler(handler) {
  unauthorizedHandler = handler
}

apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    const status = error?.response?.status
    const requestUrl = error?.config?.url || ''

    const isAuthCredentialEndpoint =
      requestUrl.includes('/auth/login') ||
      requestUrl.includes('/auth/register') ||
      requestUrl.includes('/auth/logout')

    if (status === 401 && !isAuthCredentialEndpoint && unauthorizedHandler) {
      const serverMessage = error?.response?.data?.message
      unauthorizedHandler(serverMessage)
    }

    return Promise.reject(error)
  }
)
