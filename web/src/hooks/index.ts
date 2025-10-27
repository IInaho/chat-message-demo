import { useState, useEffect, useRef, useCallback } from 'react'
import { debounce, throttle, isMobileDevice, isTabletDevice } from '../utils'

/**
 * 设备检测Hook
 */
export const useDevice = () => {
  const [isMobile, setIsMobile] = useState(isMobileDevice())
  const [isTablet, setIsTablet] = useState(isTabletDevice())

  useEffect(() => {
    const handleResize = debounce(() => {
      setIsMobile(isMobileDevice())
      setIsTablet(isTabletDevice())
    }, 100)

    window.addEventListener('resize', handleResize)
    return () => window.removeEventListener('resize', handleResize)
  }, [])

  return { isMobile, isTablet }
}

/**
 * 侧边栏管理Hook
 */
export const useSidebar = (isTablet: boolean) => {
  const [collapsed, setCollapsed] = useState(false)
  const [isVisible, setIsVisible] = useState(true)

  const toggleSidebar = useCallback(() => {
    setCollapsed(prev => !prev)
  }, [])

  const showSidebar = useCallback(() => {
    setIsVisible(true)
  }, [])

  const hideSidebar = useCallback(() => {
    setIsVisible(false)
  }, [])

  // 平板模式下自动收起侧边栏
  useEffect(() => {
    if (isTablet) {
      setCollapsed(true)
      setIsVisible(false)
    } else {
      setCollapsed(false)
      setIsVisible(true)
    }
  }, [isTablet])

  return {
    collapsed,
    isVisible,
    toggleSidebar,
    showSidebar,
    hideSidebar
  }
}

/**
 * 消息滚动管理Hook
 */
export const useMessageScroll = () => {
  const messagesEndRef = useRef<HTMLDivElement>(null)
  const messagesContainerRef = useRef<HTMLDivElement>(null)
  const [isNearBottom, setIsNearBottom] = useState(true)

  const scrollToBottom = useCallback((behavior: ScrollBehavior = 'smooth') => {
    messagesEndRef.current?.scrollIntoView({ behavior })
  }, [])

  const checkIfNearBottom = useCallback(() => {
    if (!messagesContainerRef.current) return
    
    const { scrollTop, scrollHeight, clientHeight } = messagesContainerRef.current
    const distanceFromBottom = scrollHeight - scrollTop - clientHeight
    setIsNearBottom(distanceFromBottom < 100)
  }, [])

  const scrollToBottomIfNear = useCallback(() => {
    if (isNearBottom) {
      scrollToBottom()
    }
  }, [isNearBottom, scrollToBottom])

  useEffect(() => {
    const container = messagesContainerRef.current
    if (!container) return

    const handleScroll = throttle(checkIfNearBottom, 100)
    container.addEventListener('scroll', handleScroll)
    
    return () => container.removeEventListener('scroll', handleScroll)
  }, [checkIfNearBottom])

  return {
    messagesEndRef,
    messagesContainerRef,
    scrollToBottom,
    scrollToBottomIfNear,
    isNearBottom
  }
}

/**
 * 本地存储Hook
 */
export const useLocalStorage = <T>(key: string, initialValue: T) => {
  const [storedValue, setStoredValue] = useState<T>(() => {
    try {
      const item = window.localStorage.getItem(key)
      return item ? JSON.parse(item) : initialValue
    } catch (error) {
      console.error(`Error reading localStorage key "${key}":`, error)
      return initialValue
    }
  })

  const setValue = useCallback((value: T | ((val: T) => T)) => {
    try {
      const valueToStore = value instanceof Function ? value(storedValue) : value
      setStoredValue(valueToStore)
      window.localStorage.setItem(key, JSON.stringify(valueToStore))
    } catch (error) {
      console.error(`Error setting localStorage key "${key}":`, error)
    }
  }, [key, storedValue])

  return [storedValue, setValue] as const
}

/**
 * 自动聚焦Hook
 */
export const useAutoFocus = (shouldFocus: boolean = true) => {
  const inputRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    if (shouldFocus && inputRef.current) {
      // 使用setTimeout确保DOM完全渲染
      setTimeout(() => {
        inputRef.current?.focus()
      }, 0)
    }
  }, [shouldFocus])

  return inputRef
}

/**
 * 键盘快捷键Hook
 */
export const useKeyboardShortcut = (key: string, callback: () => void) => {
  const callbackRef = useRef(callback)

  useEffect(() => {
    callbackRef.current = callback
  }, [callback])

  useEffect(() => {
    const handleKeyPress = (event: KeyboardEvent) => {
      if (event.key === key) {
        event.preventDefault()
        callbackRef.current()
      }
    }

    window.addEventListener('keydown', handleKeyPress)
    return () => window.removeEventListener('keydown', handleKeyPress)
  }, [key])
}