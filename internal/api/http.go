// HTTP 服务器的初始化与路由注册。
//
// 负责：
//   - 创建 http.Server，绑定监听地址
//   - 将 KV 操作路由（/kv/get、/kv/put、/kv/delete）挂载到对应 Handler
//   - 将 Raft 内部消息路由（/raft）挂载到 transport 层
//   - 提供 /status 端点用于健康检查与节点元信息查询

package api
