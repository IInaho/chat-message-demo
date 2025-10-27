import React from 'react'
import { Conversation } from '../../types'
import { formatRelativeTime } from '../../utils'

interface ConversationItemProps {
  conversation: Conversation
  isActive: boolean
  onClick: () => void
  onDelete: () => void
  isDeleting?: boolean
}

/**
 * 会话列表项组件
 */
export const ConversationItem: React.FC<ConversationItemProps> = ({ 
  conversation, 
  isActive, 
  onClick, 
  onDelete, 
  isDeleting 
}) => (
  <div
    className={`conversation-item ${isActive ? 'active' : ''}`}
    onClick={onClick}
  >
    <div className="conversation-info">
      <div className="conversation-title" title={conversation.title}>
        {conversation.title || '无标题'}
      </div>
      <div className="conversation-time">
        {formatRelativeTime(conversation.created_at)}
      </div>
    </div>
    <button
      className="delete-conversation-btn"
      onClick={(e) => {
        e.stopPropagation()
        onDelete()
      }}
      title="删除会话"
      aria-label="删除会话"
      disabled={isDeleting}
    >
      {isDeleting ? '...' : '×'}
    </button>
  </div>
)