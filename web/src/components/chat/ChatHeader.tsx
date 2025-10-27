import React from 'react'
import { StreamToggle } from '../chat/StreamToggle'

interface ChatHeaderProps {
  streamMode: boolean
  onToggleStreamMode: () => void
  isMobile: boolean
}

/**
 * 聊天头部组件
 */
export const ChatHeader: React.FC<ChatHeaderProps> = ({ streamMode, onToggleStreamMode, isMobile }) => {
  return isMobile ? (
    <div className="mobile-header">
      <div className="mobile-actions">
        <StreamToggle streamMode={streamMode} onToggle={onToggleStreamMode} isMobile={isMobile} />
      </div>
    </div>
  ) : (
    <div className="chat-header">
      <h1>智能对话助手</h1>
      <StreamToggle streamMode={streamMode} onToggle={onToggleStreamMode} isMobile={isMobile} />
    </div>
  )
}