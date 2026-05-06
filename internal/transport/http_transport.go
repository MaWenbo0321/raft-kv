// 基于 HTTP 的 Raft 节点间消息传输层。
//
// 负责：
//   - 实现 raft.Transport 接口，将 raftpb.Message 序列化后通过 HTTP POST 发送给目标节点
//   - 注册 /raft 路由，接收来自其他节点的消息并反序列化后投递给本地 raft Node
//   - 管理每个 Peer 的 HTTP 连接池，控制并发与超时
//   - 在发送失败时上报节点不可达，触发 raft 的重试或 leader 切换

package transport
