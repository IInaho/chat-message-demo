import React from 'react'

interface ConversationListProps {
  conversations: any[]
  currentConversationId: string | null
  isLoading: boolean
  onConversationClick: (id: string) => void
  onDeleteConversation: (id: string) => void
  isDeletingConversation: boolean
}

/**
 * 会话列表组件
 */
export const ConversationList: React.FC<ConversationListProps> = ({
  conversations,
  currentConversationId,
  isLoading,
  onConversationClick,
  onDeleteConversation,
  isDeletingConversation
}) => {
  if (isLoading) {
    return (
      <div className="loading-conversations">
        <div className="loading-spinner"></div>
        <span>加载中...</span>
      </div>
    )
  }

  if (conversations.length === 0) {
    return (
      <div className="no-conversations">
        <div className="no-conversations-icon">💬</div>
        <div className="no-conversations-text">暂无会话记录</div>
        <div className="no-conversations-hint">点击上方按钮创建新会话</div>
      </div>
    )
  }

  return (
    <div className="conversations-list">
      {conversations.map((conversation) => (
        <ConversationItem
          key={conversation.id}
          conversation={conversation}
          isActive={currentConversationId === conversation.id}
          onClick={() => onConversationClick(conversation.id)}
          onDelete={() => onDeleteConversation(conversation.id)}
          isDeleting={isDeletingConversation}
        />
      ))}
    </div>
  )
}

// 导入ConversationItem组件
import { ConversationItem } from './ConversationItem'