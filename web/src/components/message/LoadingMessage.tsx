import React, { useState, useEffect } from 'react'

/**
 * 加载状态组件 - 优化消息等待效果
 */
export const LoadingMessage: React.FC = () => {
  const [dots, setDots] = useState(0);
  
  useEffect(() => {
    const interval = setInterval(() => {
      setDots(prev => (prev + 1) % 4); // 0, 1, 2, 3, 0, 1, 2, 3...
    }, 500);
    
    return () => clearInterval(interval);
  }, []);
  
  // 根据点的数量显示不同的加载动画
  const renderDots = () => {
    return Array.from({ length: 3 }, (_, i) => (
      <span 
        key={i} 
        className={`typing-dot ${i < dots ? 'active' : ''}`}
      ></span>
    ));
  };
  
  return (
    <div className="message-item assistant-message loading-message">
      <div className="message-item-content">
        <div className="typing-indicator">
          {renderDots()}
        </div>
        <span className="thinking-text">思考中{Array(dots).fill('.').join('')}</span>
      </div>
    </div>
  );
}