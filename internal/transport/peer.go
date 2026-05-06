// 单个 Peer 节点的连接与发送管理。
//
// 负责：
//   - 维护目标节点的地址、HTTP Client 实例
//   - 提供带重试的 Send(msg) 方法
//   - 记录连续失败次数，超过阈值后标记该 Peer 为不可达并通知上层
//   - 支持在集群成员变更时动态更新 Peer 地址

package transport
