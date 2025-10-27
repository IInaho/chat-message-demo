import React from 'react'

interface WelcomeMessageProps {
  onCreateConversation: () => void
}

/**
 * 欢迎消息组件
 */
export const WelcomeMessage: React.FC<WelcomeMessageProps> = ({ onCreateConversation }) => (
  <div className="welcome-message">
    <div className="welcome-content">
      <h3>欢迎使用智能对话助手</h3>
      <p>点击下方按钮创建新会话开始对话</p>
      <button className="welcome-create-btn" onClick={onCreateConversation}>
        创建新会话
      </button>
    </div>
  </div>
)