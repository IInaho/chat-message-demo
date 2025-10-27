import React from 'react'

interface MobileMenuButtonProps {
  onClick: () => void
}

/**
 * 移动端菜单按钮组件
 */
export const MobileMenuButton: React.FC<MobileMenuButtonProps> = ({ onClick }) => (
  <button className="mobile-menu-btn" onClick={onClick} title="菜单">
    <span className="menu-icon"></span>
  </button>
)