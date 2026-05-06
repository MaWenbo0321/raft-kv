// 集群成员信息的维护与变更管理。
//
// 负责：
//   - 存储当前集群所有节点的 ID → 地址映射
//   - 处理 ConfChange（AddNode / RemoveNode）事件，同步更新本地成员视图
//   - 提供 LeaderID()、Members() 等查询接口
//   - 与 transport 层协作，在成员变更后动态增删 Peer 连接

package cluster
