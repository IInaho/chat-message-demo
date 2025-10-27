/**
 * API基础配置
 */
export const API_BASE_URL = ''
export const DEFAULT_HEADERS = {
  'Content-Type': 'application/json',
}

/**
 * API响应格式
 */
export interface ApiResponse<T> {
  success: boolean
  data?: T
  error?: string
}

/**
 * 创建API请求
 */
export const createApiRequest = async (
  endpoint: string,
  options: RequestInit = {},
  userId?: string
): Promise<Response> => {
  const headers: Record<string, string> = {
    ...DEFAULT_HEADERS,
    ...(options.headers as Record<string, string> || {}),
  }

  if (userId) {
    headers['X-User-ID'] = userId
  }

  const response = await fetch(`${API_BASE_URL}${endpoint}`, {
    ...options,
    headers,
  })

  return response
}

/**
 * 处理API响应
 */
export const handleApiResponse = async <T>(response: Response): Promise<T> => {
  if (!response.ok) {
    throw new Error(`HTTP ${response.status}: ${response.statusText}`)
  }

  const result = await response.json()
  
  if (result.success) {
    return result.data as T
  }
  
  throw new Error(result.error || 'API请求失败')
}