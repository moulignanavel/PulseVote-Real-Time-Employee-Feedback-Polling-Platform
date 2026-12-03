import { apiClient } from './apiClient'

export function extractApiError(error, fallbackMessage = 'Something went wrong. Please try again.') {
  const apiMessage = error?.response?.data?.message
  if (typeof apiMessage === 'string' && apiMessage.trim()) {
    return apiMessage
  }
  if (error?.code === 'ECONNABORTED') {
    return 'Request timed out. Please check if the backend server is running.'
  }
  if (error?.message === 'Network Error') {
    return 'Unable to reach the PulseVote backend server.'
  }
  return fallbackMessage
}

export async function registerUser({ fullName, workspaceName, email, password }) {
  const response = await apiClient.post('/auth/register', {
    fullName,
    workspaceName,
    email,
    password,
  })
  return response.data?.data?.user
}

export async function loginUser({ email, password }) {
  const response = await apiClient.post('/auth/login', {
    email,
    password,
  })
  return response.data?.data?.user
}

export async function getCurrentUser() {
  const response = await apiClient.get('/auth/me')
  return response.data?.data?.user
}

export async function logoutUser() {
  const response = await apiClient.post('/auth/logout')
  return response.data
}
