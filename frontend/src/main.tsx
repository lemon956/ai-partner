import React from 'react';
import ReactDOM from 'react-dom/client';
import App from './App';
import './styles.css';
import './ui-theme.css';
import './themes.css';

// 浏览器客户端独立挂载，管理后台有自己的入口和登录状态。严格模式下要保证副作用可以重复建立与清理。
ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode><App /></React.StrictMode>,
);
