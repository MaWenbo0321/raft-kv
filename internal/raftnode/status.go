// 节点状态查询。
//
// 负责：
//   - 封装 node.Status() 返回的原始状态，转为业务友好的结构体
//   - 暴露当前节点角色（Leader/Follower/Candidate）、任期、已提交索引
//   - 提供 IsLeader() 快捷判断，供 handler 层做请求转发决策

package raftnode
