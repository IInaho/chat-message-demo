import React from 'react'
import ReactDOM from 'react-dom/client'
import App from './App.tsx'
import './index.css'

// 类型安全的根元素获取
const rootElement = document.getElementById('root')
if (!rootElement) {
  throw new Error('Root element not found')
}

// 创建React根
const root = ReactDOM.createRoot(rootElement)

// 渲染应用
root.render(
  <React.StrictMode>
    <App />
  </React.StrictMode>
)