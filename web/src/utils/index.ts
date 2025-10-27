import { format, formatDistanceToNow } from 'date-fns'
import { zhCN } from 'date-fns/locale'

/**
 * 生成唯一ID
 */
export const generateId = (): string => {
  const timestamp = Date.now().toString(36)
  const randomPart = Math.random().toString(36).substr(2, 9)
  const counter = Math.floor(Math.random() * 1000).toString(36)
  return `${timestamp}-${randomPart}-${counter}`
}

/**
 * 格式化本地时间
 */
export const formatLocalTime = (isoString: string): string => {
  try {
    return format(new Date(isoString), 'HH:mm')
  } catch {
    return ''
  }
}

/**
 * 格式化相对时间
 */
export const formatRelativeTime = (isoString: string): string => {
  try {
    return formatDistanceToNow(new Date(isoString), { 
      addSuffix: true, 
      locale: zhCN 
    })
  } catch {
    return ''
  }
}

/**
 * 根据内容生成会话标题
 */
export const generateConversationTitle = (content: string): string => {
  if (!content) return '新会话'
  
  // 移除多余的空白字符
  const cleanContent = content.trim().replace(/\s+/g, ' ')
  
  // 如果内容很短，直接用作标题
  if (cleanContent.length <= 10) {
    return cleanContent
  }
  
  // 取前10个字符，并在末尾添加省略号
  return cleanContent.substring(0, 10) + '...'
}

/**
 * 检查是否为移动端设备
 */
export const isMobileDevice = (): boolean => {
  return window.innerWidth <= 768
}

/**
 * 检查是否为平板设备
 */
export const isTabletDevice = (): boolean => {
  return window.innerWidth > 768 && window.innerWidth <= 1024
}

/**
 * 防抖函数
 */
export const debounce = <T extends (...args: any[]) => any>(
  func: T,
  wait: number
): T => {
  let timeout: NodeJS.Timeout | null = null
  
  return ((...args: Parameters<T>) => {
    timeout && clearTimeout(timeout)
    timeout = setTimeout(() => func(...args), wait)
  }) as T
}

/**
 * 节流函数
 */
export const throttle = <T extends (...args: any[]) => any>(
  func: T,
  limit: number
): T => {
  let inThrottle = false
  
  return ((...args: Parameters<T>) => {
    if (!inThrottle) {
      func(...args)
      inThrottle = true
      setTimeout(() => inThrottle = false, limit)
    }
  }) as T
}