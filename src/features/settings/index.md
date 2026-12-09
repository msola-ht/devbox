# 设置页面索引

在 `/settings` 页面管理代理设置和工作区终端偏好。

- [settings-page.tsx](settings-page.tsx)：设置页面入口。
- [proxy-settings-card.tsx](proxy-settings-card.tsx) 组合配置表单、连接检查和配置恢复界面。
- [terminal-settings-card.tsx](terminal-settings-card.tsx) 读取当前平台的终端选项，保存所有工作区共用的宿主偏好，并展示不可用、加载和错误状态。
- [proxy-mode-switcher.tsx](proxy-mode-switcher.tsx) 在侧栏底部展示及切换代理模式，展开菜单时读取系统代理地址。
- [system-proxy-status.tsx](system-proxy-status.tsx) 展示系统代理配置与实际路由的响应式网格及失败重试。
- [proxy-config.tsx](proxy-config.tsx) 读取和保存代理配置，在侧栏与设置页之间共享已保存配置及写入状态。
- [use-proxy-settings.ts](use-proxy-settings.ts) 管理表单草稿、未保存状态和连接检查。
- [system-proxy.tsx](system-proxy.tsx) 共享系统代理展示结果，在有界面订阅时协调读取、重试与取消。

[业务模块索引](../index.md) · [项目架构](../../../ARCHITECTURE.md)
