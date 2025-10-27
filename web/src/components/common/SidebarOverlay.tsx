import React from 'react'

interface SidebarOverlayProps {
  onClick: () => void
}

/**
 * 移动端侧边栏遮罩组件
 */
export const SidebarOverlay: React.FC<SidebarOverlayProps> = ({ onClick }) => (
  <div className="sidebar-overlay" onClick={onClick} />
)