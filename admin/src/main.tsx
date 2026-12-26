import React from 'react';
import ReactDOM from 'react-dom/client';
import App from './App';
// 与客户端共享基础样式，再按顺序加载管理后台布局、模型目录和评测页的局部规则。
import '../../frontend/src/styles.css';
import '../../frontend/src/ui-theme.css';
import './admin.css';
import './shell.css';
import './catalog.css';
import './memory-lab.css';
import './paper-benchmark.css';
ReactDOM.createRoot(document.getElementById('root')!).render(<React.StrictMode><App/></React.StrictMode>);
