import React from 'react'
import { Conversation } from '../../types'
import { ConversationList } from '../conversation/ConversationList'

interface SidebarProps {
  conversations: Conversation[]
  currentConversationId: string | null
  isLoadingConversations: boolean
  isCreatingConversation: boolean
  isDeletingConversation: boolean
  collapsed: boolean
  isVisible: boolean
  isMobile: boolean
  streamMode?: boolean
  onNewConversation: () => void
  onConversationClick: (id: string) => void
  onDeleteConversation: (id: string) => void
  onToggleSidebar: () => void
  onToggleStreamMode?: () => void
}

/**
 * 侧边栏组件
 */
export const Sidebar: React.FC<SidebarProps> = ({
  conversations,
  currentConversationId,
  isLoadingConversations,
  isCreatingConversation,
  isDeletingConversation,
  collapsed,
  isVisible,
  isMobile,
  streamMode,
  onNewConversation,
  onConversationClick,
  onDeleteConversation,
  onToggleSidebar,
  onToggleStreamMode
}) => {
  return (
    <aside className={`sidebar ${collapsed ? 'collapsed' : ''} ${isVisible ? 'visible' : ''} ${isMobile ? 'mobile' : ''}`}>
      <div className="sidebar-header">
        <button
          className="new-conversation-btn"
          onClick={onNewConversation}
          disabled={isCreatingConversation}
          title="新建会话"
        >
          <span className="icon">+</span>
          {!collapsed && <span>新建会话</span>}
        </button>
        
        {!isMobile && (
          <button 
            className="toggle-sidebar-btn"
            onClick={onToggleSidebar}
            title={collapsed ? "展开侧边栏" : "收起侧边栏"}
          >
            <span className="icon">{collapsed ? '→' : '←'}</span>
          </button>
        )}
      </div>
      
      <div className="sidebar-toolbar">
        {onToggleStreamMode && (
          <div className="stream-mode-control">
            <button
              className={`stream-mode-btn ${streamMode ? 'active' : ''}`}
              onClick={onToggleStreamMode}
              title={streamMode ? "关闭流式响应" : "开启流式响应"}
            >
              <span className="stream-icon">{streamMode ? '⚡' : '○'}</span>
              {!collapsed && (
                <div className="stream-info">
                  <span className="stream-label">{streamMode ? '流式模式' : '普通模式'}</span>
                  <span className="stream-desc">{streamMode ? '实时响应' : '完整响应'}</span>
                </div>
              )}
            </button>
          </div>
        )}
      </div>
      
      <ConversationList
        conversations={conversations}
        currentConversationId={currentConversationId}
        isLoading={isLoadingConversations}
        onConversationClick={onConversationClick}
        onDeleteConversation={onDeleteConversation}
        isDeletingConversation={isDeletingConversation}
      />
    </aside>
  )
}