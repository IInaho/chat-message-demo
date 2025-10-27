import React from 'react'

interface StreamToggleProps {
  streamMode: boolean
  onToggle: () => void
  isMobile?: boolean
}

/**
 * 流式模式切换组件
 */
export const StreamToggle: React.FC<StreamToggleProps> = ({ streamMode, onToggle, isMobile = false }) => {
  return isMobile ? (
    <button 
      className={`stream-toggle-btn ${streamMode ? 'active' : ''}`}
      onClick={onToggle}
      title={streamMode ? "流式模式开启" : "流式模式关闭"}
    >
      <span className="stream-icon">⚡</span>
    </button>
  ) : (
    <div className="stream-toggle">
      <label>
        <input type="checkbox" checked={streamMode} onChange={onToggle} />
        流式响应模式
      </label>
    </div>
  )
}