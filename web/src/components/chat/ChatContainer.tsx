import React, { useRef } from 'react'
import { Message } from '../../types'
import { MessageList } from '../chat/MessageList'
import { ChatInput } from '../chat/ChatInput'

interface ChatContainerProps {
  messages: Message[]
  isLoading: boolean
  isLoadingMessages: boolean
  isStreaming: boolean
  currentConversationId: string | null
  inputValue: string
  onInputChange: (value: string) => void
  onSubmit: (e: React.FormEvent) => void
  onCreateConversation: () => void
  autoFocus?: boolean
  messagesEndRef?: React.RefObject<HTMLDivElement>
}

/**
 * 聊天容器组件
 */
export const ChatContainer: React.FC<ChatContainerProps> = ({
  messages,
  isLoading,
  isLoadingMessages,
  isStreaming,
  currentConversationId,
  inputValue,
  onInputChange,
  onSubmit,
  onCreateConversation,
  autoFocus = true,
  messagesEndRef
}) => {
  const messagesContainerRef = useRef<HTMLDivElement>(null)

  return (
    <div className="chat-container">
      <div className="messages-container" ref={messagesContainerRef}>
        <MessageList
          messages={messages}
          isLoading={isLoading}
          isLoadingMessages={isLoadingMessages}
          isStreaming={isStreaming}
          currentConversationId={currentConversationId}
          onCreateConversation={onCreateConversation}
          messagesEndRef={messagesEndRef}
        />
      </div>

      <ChatInput
        inputValue={inputValue}
        onInputChange={onInputChange}
        onSubmit={onSubmit}
        disabled={isLoading || isStreaming || !currentConversationId}
        isLoading={isLoading}
        placeholder={currentConversationId ? "请输入您的问题..." : "请先创建或选择一个会话"}
        autoFocus={autoFocus}
      />
    </div>
  )
}