1. 项目概述
   在已有的 ARP 扫描（L3 IP 发现）基础上，增加 PROFINET DCP（L2 广播发现） 和 S7 协议深度读取（L7 信息提取） 功能。 目标是构建一个能够发现无 IP 设备、精准识别设备型号（订货号）、固件版本，并生成设备清单的工具。

2. 预备工作：核心架构重构 (关键路径)
   目标： 解决现代码以 IP 为键无法支持无 IP 设备的问题，建立多协议融合的基础。

   R0.1 - 数据模型迁移 (核心):
   必须将主存储结构从 `map[IP]*hostInfo` 重构为 `map[MAC]*hostInfo`。MAC 地址（字符串格式）作为唯一索引键。

   R0.2 - 多 IP 支持:
   `hostInfo` 结构体需支持列表形式存储 IP 地址。需能区分源自 ARP 的有效 IP 和源自 DCP 的 IP信息（含 IP、子网掩码、网关，可能为 0.0.0.0）。

   R0.3 - 结果呈现规范:
   对于 IP 为 `0.0.0.0` 或跨网段的设备（DCP Only），在结果列表中应标记为 `[No IP]` 或 `[L2 Only]`，并置于列表底部或单独分组，而非直接忽略。

   R0.4 - 接口依赖松绑:
   修改 `selectDevice` 逻辑，允许在仅进行 DCP 扫描模式下（或 ARP 失败时），放宽对接口 IPv4 地址的强制校验，允许 L2 扫描在无 IP 接口上运行。

   R0.5 - 线程安全 (新增):
   鉴于 ARP、DCP 和 S7 模块将并发读写同一数据结构，必须实现严格的线程安全机制（如 `sync.RWMutex` 或分段锁），确保在高并发下数据的一致性。

3. 核心功能模块需求
   模块 A：PROFINET DCP 扫描 (Layer 2)
   目标： 发现所有支持 PROFINET 的设备（无论 IP 是否配置正确，或者是否有 IP）。 技术栈： gopacket

   R1.1 - 广播发送与捕获 (修正):
   - 发送：构建 EtherType 为 0x8892 的以太网帧。目标 MAC 为组播 `01:0E:CF:00:00:00`。Frame ID 为 `0xFEFE` (Identify Request)。包含 "All Selector"。
   - 捕获：**必须使用独立的 pcap handle** 或扩展 BPF 过滤器（`arp or ether proto 0x8892`）。推荐使用独立 goroutine 监听 `0x8892`，以免干扰 ARP 高速扫描逻辑。

   R1.2 - 响应解析 (增强):
   - 监听并捕获 `0x8892` 类型的响应包。Frame ID 应为 `0xFEFF` (Identify Response)。
   - 字节序：BigEndian。
   - 必须解析的关键字段 (TLV Block)：
     - Device Name (Block 0x02, NameOfStation): 设备站名。
     - IP Parameter (Block 0x01): IP、掩码、网关。
     - Device Properties (Block 0x00): 包含 Vendor ID 和 Device ID。
     - Device Options: 硬件/固件版本。
   - 不考虑 802.1Q VLAN tag；若存在 VLAN tag，当前版本不解析。

   R1.3 - 数据关联:
   以 MAC 地址 作为唯一键，将 DCP 扫描到的信息合并入 R0.1 重构后的主 Map 中。
   DCP-only 设备允许 IP=0.0.0.0；最终结果中 DCP-only 按 MAC 排序，并参与“重复 MAC/相近 MAC”告警。

   R1.4 - 环境适应性 (新增):
   - **填充 (Padding)：** 构建 DCP 请求包时，必须填充 Payload 至最小以太网帧长（60字节，不含 FCS），防止被部分严格的工业交换机丢弃。
   - **防火墙警告：** 增加逻辑：若 ARP 发现设备数量 > 0 但 DCP 发现数量 = 0 且接口非回环，应在输出中提示：“检测到 Windows 防火墙可能阻止了 DCP 广播响应 (EtherType 0x8892)，请尝试关闭防火墙或添加例外。”

   模块 B：S7 协议深度信息读取 (Layer 7)
   目标： 对有 IP 的西门子设备进行“体检”，获取精确的硬件订货号。 技术栈： gos7 (github.com/robinson/gos7)

   R2.0 - 目标筛选策略 (新增):
   明确触发 S7 扫描的前置条件，避免全网段盲扫端口 102：
   - 条件 1：DCP 响应中 Vendor ID 指向 Siemens。
   - 条件 2：MAC 地址 OUI 匹配 Siemens (`00:1C:06` 等)。
   - 条件 3：用户显式开启 `--scan-s7` 参数（可选）。

   R2.1 - 独立并发控制 (修正):
   - 连接参数适配：默认 Rack 0, Slot 1 (S7-1200/1500)，失败重试 Rack 0, Slot 2 (S7-300/400)。
   - **Worker Pool:** 严禁使用主扫描的 `workersFlag` (默认 4096)。必须建立一个**独立的微型 Worker Pool**（建议全局最大并发 3-5 个连接），通过信号量或缓冲 Channel 控制，防止对 PLC 造成 DoS。

   R2.2 - SZL (系统状态列表) 读取:
   - SZL ID 0x0011 (Module Identification), Index 0x0000 -> 提取 Order Code。
   - SZL ID 0x001C (Component Identification) -> 提取固件版本。

   R2.3 - Legacy 兼容性与安全封装:
   - **Safe Wrapper:** 必须创建一个名为 `SafeS7Client` 的 Wrapper，物理隔离/隐藏底层库的 Write 方法。
   - **Legacy Support:** S7-200 Smart 兼容性处理（读取 `DB1.DBW0`）必须包裹在严格的 `Recover` 块中，防止因访问非法地址导致 Panic。

   R2.4 - 错误状态定义 (明确):
   定义 "S7 Port Open (Locked)"：
   - TCP 连接成功 (Port 102 Open) 且 COTP 握手成功。
   - 但在 S7 Setup Communication 或 Read SZL 阶段收到拒绝码（如 `0x0001` Hardware Fault, `0x0003` Access Denied, 权限不足错误码 0x01D00000 等）或发生应用层超时。
   - 其他未定义的 S7 协议错误应被记录为 "S7 Error: [Code]"，防止被误判为超时或离线。

4. 数据融合与处理流程
   为了保证数据的完整性和准确性，程序应遵循以下流水线：

   第一步：并发 ARP + DCP 扫描
   同时启动 ARP 扫描（获取 IP <-> MAC）和 DCP 广播（获取 MAC <-> Name/Model）。DCP 运行在独立 Goroutine。
   输出： 一个基于 MAC 的资产列表。

   第二步：筛选目标
   根据 R2.0 的策略筛选出适合进行 S7 深度扫描的目标列表。

   第三步：低并发深度扫描 (S7)
   使用独立的微型 Worker Pool 对筛选出的目标进行 S7 信息读取。
   将获取到的 Order Code 补充到资产列表中。
   
   输出排序：有 IP 按 IP 升序；无 IP (DCP-only) 按 MAC 升序并置于末尾。

5. 非功能性需求 (关键：工控安全)
   N1 - 安全性 (Safety):
   只读原则： 封装 gos7 库时，必须移除或禁用所有 Write (写入) 相关的方法。
   连接释放： 无论程序正常结束还是异常 Panic，必须通过 defer 强制关闭 TCP 连接。

   N2 - 性能与资源 (Performance):
   DCP 绑定： Windows 下需要让用户选择使用哪块网卡发送 DCP 广播。
   并发限制： 严格遵守 R2.1 的独立并发控制。

6. 测试与验证计划 (新增)
   T1 - PCAP 回放测试:
   必须提交包含真实 PROFINET DCP 交互（Request/Response）和 S7 握手流量的 `.pcap` 文件，并编写 Go test 用例验证解码逻辑的准确性。

   T2 - 互操作性验证:
   要求提供针对至少一款物理 PLC (S7-1200/1500) 或仿真器 (PLCSIM Advanced) 的验证日志或截图，证明工具能正确解析字段且不会导致设备报警。
   
   ... (保留其他 T3-T11)
   
   T12 - VLAN tag 场景
   前置：网络启用 802.1Q VLAN tag。
   步骤：运行 DCP 扫描。
   期望：文档明确限制：VLAN Tagged 数据包可能因网卡驱动剥离 Tag 或 BPF 过滤而无法被应用层捕获。

   ... (保留 T13-T21)