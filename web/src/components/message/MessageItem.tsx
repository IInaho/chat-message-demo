import React from 'react'
import { Message } from '../../types'

interface MessageItemProps {
  message: Message
}

/**
 * 消息组件 - 用户消息在右侧，助手消息在左侧
 * 根据role字段保持样式一致性
 */
const MessageItemComponent: React.FC<MessageItemProps> = ({ message }) => {
  // 处理消息内容，确保空行也能正确显示
  const renderContent = () => {
    if (!message.content.trim()) {
      return <p className="empty-line">{'\u00A0'}</p>;
    }
    
    return message.content.split('\n').map((line, i) => (
      <p key={`${message.id}-line-${i}`} className={line.trim() === '' ? 'empty-line' : ''}>
        {line || '\u00A0'}
      </p>
    ));
  };
  
  return (
    <div className={`message-item ${message.isUser ? 'user-message' : 'assistant-message'} ${message.isStreaming ? 'streaming' : ''}`}>
      <div className={`message-item-content ${message.isStreaming ? 'streaming' : ''}`}>
        {renderContent()}
        {message.isStreaming && (
          <span className="streaming-cursor">▋</span>
        )}
      </div>
      <div className="message-item-time">
        {message.timestamp}
        {message.isStreaming && <span className="streaming-indicator"> 正在输入...</span>}
      </div>
    </div>
  );
}

/**
 * 使用React.memo包装组件，确保消息内容或状态变化时才重新渲染
 */
export const MessageItem = React.memo(MessageItemComponent, (prevProps, nextProps) => {
  // 自定义比较函数：只有当消息内容或isStreaming状态变化时才重新渲染
  return (
    prevProps.message.content === nextProps.message.content &&
    prevProps.message.isStreaming === nextProps.message.isStreaming &&
    prevProps.message.isUser === nextProps.message.isUser &&
    prevProps.message.timestamp === nextProps.message.timestamp
  )
})