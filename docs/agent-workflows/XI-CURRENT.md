# XI 当前工作入口

- [当前代码位置、组件与验证入口](../community/contribution-map.md)
- [当前协作规则](AGENT-PROTOCOL.md)和[维护执行记录](EXECUTION-RECORD.md)
- [版本及已安装验收](../community/release-readiness.md)

FPV29 的媒体恢复修正和已签前驱检查见[维护记录](EXECUTION-RECORD.md#2026-12-15--fpv29-media-observation-recovery)；已发布版本仍以发行权威为准。

## 历史本地引用

2026 年 9 月的工作记录中有 119 处引用，指向当时的 `output/` 或内部协作档案。公开仓可复核的是记录正文、保留的代码与配置，以及表中列出的适用范围。原始日志、收据与私有裁定需在当时的档案或执行环境中核对。

下列四份计划是历史 runner 的摘要输入。计划内的原始地址按当时工作区解释。表内目录以当时的仓库根为起点。

| 计划 | 当时的材料 | 适用范围 |
| --- | --- | --- |
| [xi-a0-capacity-resource-review-2026-09-09.md](../planning/xi-a0-capacity-resource-review-2026-09-09.md) | `output/xi-a0-capacity/resource-preflight.json`<br>`output/xi-a0-capacity/code-binding.json` | 2026-09-09 容量资格的资源预检与代码绑定，由 checkpoint runner 记录计划摘要。 |
| [xi-a0-checkpoint-performance-plan-2026-09-09.md](../planning/xi-a0-checkpoint-performance-plan-2026-09-09.md) | `output/xi-a0-storage/store-performance.json`<br>`output/xi-a0-storage/store-locality-performance.json`<br>`output/xi-a0-storage/http-period-performance.json` | 2026-09-09 WAL checkpoint 对照所引用的既有 Store、局部性及 HTTP 测量，由 checkpoint runner 记录计划摘要。 |
| [xi-a0-plan-cache-diagnostic-2026-09-09.md](../planning/xi-a0-plan-cache-diagnostic-2026-09-09.md) | `output/xi-a0-plan-cache-plan/queries.json`<br>`output/xi-a0-plan-cache-plan/preflight.json`<br>`output/xi-a0-plan-cache-plan/failed-source-files.json` | 2026-09-09 只读计划缓存诊断的查询集、预检与失败源清单，由诊断 runner 校验计划身份。 |
| [xi-a0-qualification-resource-disposition-2026-09-09.md](../planning/xi-a0-qualification-resource-disposition-2026-09-09.md) | `output/xi-a0-resource-preparation/resource-inventory.json`<br>`output/xi-a0-resource-preparation/inventory.py` | 2026-09-09 资格准备阶段的资源清点和清点脚本，由最终资格 runner 记录计划摘要。 |

以下是 2026 年 10 月及之前的工作记录。

> **历史引用。** 2026-09-11 的新 A 返修、R35 收口与用量基线文件来自当时的执行工作区。文件名保留用于历史溯源。该节的用量是单任务历史样本，各交付结果仅覆盖各自的 Local 候选。本公开副本保留文内记载，原件需回到当时的工作区或档案查阅。

> Public-copy note: private workstation paths and target identifiers use explicit placeholders. The private original is retained. These historical notes are not portable commands or a new qualification result.

## 2026-10-10 总览说明层级、活动重点与时间趋势原预览验收通过

基于已通过原预览验收的 `aa3fecf`，摘要、趋势、活动、费用、模型和用途各有原生可展开“说明”；权限、断开、范围缺口及完整性未知仍直接可见。活动卡改为读取／写改两项大数字和非零结果，失败及未知显式标出，零分类保留在说明，来源选择仍由次级入口可操作。趋势改为按真实时段位置绘制的细直线与点：未知空桶不补零，未知非零只显示观察点，完整相邻时段才连线，完整零和负费用在真实轴域可见；时间和值可键盘聚焦读取，专题仍进整个原范围。金额趋势标题随网关已计／计算参考口径变化，无新 API、权限、依赖或自动刷新。

固定 Node 22.23.1/npm 10.9.8 下 Overview/App 定向 109 项、`check`、`build` 与精确 dist 清单通过；`ac9102131c85de9ef083db889da8e35281109189` 的清单仅引用 `index-CGAwlqkF.js`／`index-CuIMSh6Y.css`，SHA-256 `0542ea465e65c8efd5c5cabbda3b8af0a76b9871d6ba5ba7611b548895b145d0`。总体随后在原 61712、原 label／PG／公开合成账号实载同一产物：六处说明开关、活动读 6／写改 2 及失败 2、唯一非零且完整性未知的 12 请求空心点（0 连线）、键盘秒级读数与切换清空、两种费用口径标题和全范围专题／活动 URL 均通过。1648px 文档高 1618px（前批 1591px，本轮不宣称再缩短）；1440／1024／360px 无卡片横溢，360px 展开说明与长读数仍可用。连续完整折线和负金额由定向组件数据验证，原浏览器样例未覆盖；也没有 ECS／生产验收。Go 1.25.12 embedded test、harness 编译通过。最终输出 `/private/tmp/xi-ui-reading-20261009/browser-overview-line-help-20261010`，详见总体第47份 §16 与第61份当前入口。预览保留在正常视口和原默认筛选；本任务未推送或发布。

---

## 2026-10-10 总览两排观测台本地候选，原预览最终验收通过

在已通过原预览定向验收的 `6c7ae51` 产品上，用户同意继续收紧总览。原正常视口 1648×822 时文档高 2423px，活动区约 404px、趋势 454px、项目排行 535px、模型排行 504px；各自成段和重复口径说明使首页仍像长报告。本次把顶部筛选和四项 KPI 保持原状，下面改为趋势约 2/3＋紧凑活动摘要约 1/3，第二排项目费用构成＋模型请求分布；窄屏单列。活动读写各按真实次数与来源报告完成／失败／可选缺失／未知文字汇总，不再用两条等长长图；来源选择、关系、范围代码与应用归属收进次级展开，默认范围及采集限制仍可见，全范围活动入口仍直接可用。近期和待关注明细默认折叠。

项目费用按现有来源项目／应用切换，使用原生 SVG 小环和金额／占比列表：主要组、其他、未归属共同对上完整金额分母才画；零额、负额、非整数金额或合计不符时不画环并保留原始金额。键盘可聚焦图段、列表保留同一阅读精确下钻；极小金额以列表为准。模型横条从零起点按本卡最大请求数同尺度比较，准确占比仍用完整请求分母，非负安全整数及合计校验失败时不画条。用途缺项收为紧凑提示，有数据继续显示完整入口。普通文字沿用 13px，无新 API、依赖、后台语义、权限或真实流量变动。

总体在原 61712 预览加载前一构建后反馈：正常视口整体高从 2423px 降到 1770px，首排结构改善；同时观察到键盘聚焦 project-9011 时，鼠标停在 project-9007 行会覆盖环形读数，模型卡仍高 556px、费用卡 516px。本地收尾将环形焦点和悬停分别记录，焦点优先、失焦后恢复悬停；模型每行请求数／占比／金额并排且缩小行距，费用列表桌面项目／金额／占比同行，费用卡按自身可用宽度把环与列表折行，窄屏模型行自然换行。完整数值、13px 正文和精确下钻保留。

总体对上一构建的原 61712 复核反馈：1648px 页面高 1591px（前版 2423px），费用卡 377px、模型卡 334px，焦点读数正确；1024px 与 360px 没有页面或卡片溢出。1440px 的费用内容宽 522.5px 时，原 540px 阈值过早将环与列表折行，费用卡高 575px；本地仅把该阈值收至 480px，保留 360px 金额行规则。应用维度实测环形名称与金额正确，但卡片可见标题仍写项目；标题现随维度显示“项目费用构成”或“应用费用构成”，回归断言覆盖切换。

最终候选 `f15b8f837cc702cd4709972892cd70f3c057ba44` 的定向 103 项、`check`、正式 `build`、dist 清单与差异检查通过；清单 SHA-256 `bdd7d5697205e5e91056a5e259cf5c090dc6cd3d58cde8e1be480760465c227c`。总体在原 61712、同一标签和 PG 合成账号实载 `index-BRx2VWzh.js`／`index-DrjXf54Z.css` 完成最终验收：1440px 费用图／列表并排、卡高 377px（误折行时 575px），1648px 页面高 1591px（旧 2423px，约降 34%）；焦点读数、应用标题与归属金额、费用／模型／活动精确下钻，以及 1024px／360px 无横溢和窄屏键盘读取均通过。Go 1.25.12 embedded test、harness 编译及预览精确 stop/PASS 亦通过。详细数值与证据见 [EXECUTION-RECORD.md](./EXECUTION-RECORD.md)、总体第47份 §15、第61份当前入口及 reports 索引；输出 `/private/tmp/xi-ui-reading-20261009/browser-overview-composition-ready-20261010`。本任务未推送或发布。

---

## 2026-10-10 总览图表与精确导航原预览定向验收通过

总体在原 `https://127.0.0.1:61712/`、同一 macOS 会话标签和原 PG 合成账号下，最终加载 `6c7ae51` 的 `index-BUEVc91r.css`，输出目录 `/private/tmp/xi-ui-reading-20261009/browser-overview-charts-final-20261010`；此前 ready 与 charts 两轮预览均按精确 stop 正常 PASS。最终 1440px 视口的文档宽 1425px，趋势纵轴底、柱图底、零刻度底同为 546.49px；360px 视口的文档宽 345px，轴与图底同为 1549.88px，资源图为同一 x=41、各宽 263px 的单列两行，活动工具栏宽 263px，页面无横向溢出。最后已恢复正常视口并返回总览。

同一批浏览器复核了来源报告资源读 6＝完成 3／失败 2／可选缺失 1／未知 0，条宽分别为 50%／33.33%／16.67%；写改 2＝完成 2，条宽 100%。模型 `browser-model-01` 下钻到 usage/model 的 1 请求／¥0.000023 与 req01，刷新保留选择；返回再点 `project-9011`，费用依据为 ¥0.000034 与 req12。键盘聚焦趋势显示准确起止、12 条已知请求及期间完整性未知；近期列表默认关闭，展开可切到费用；活动入口保留完整 from/to，详情顶端为 0 且获焦点。最终样式收尾没有重改导航，最后仍定向复验了活动入口。

固定 Node 22.23.1/npm 10.9.8 的 Overview/App 定向 94 项、`check`、正式 `build` 与精确 dist 清单通过；Go 1.25.12 的 `internal/webui` 检查与预览 harness 编译由总体在最终候选验证。当前清单 SHA-256 `5a57e67b86518d286a14ddbb095dcca71d9afc0acfb0d7830fb9eecad85d7af0`。这是本机合成账号／PG 的 Local 浏览器证据，不是 ECS 或真实调用；用途缺项仍未提供，趋势只支持精确阅读与整个范围专题，资源入口仍是全范围活动，没有结果过滤、活动时序或自动刷新。无推送、发布或真实流量操作。

---

## 2026-10-10 A「专业观测台」总览图表与精确导航本地候选

在 `b316aac` 候选上，总览将工作活动放在费用分析前：读取与写入尝试按来源报告完成／失败／可选不存在／未确认绘制分布，缺失或合计不符时明确留空。费用区显示来源项目金额排行、模型及用途请求构成；组点击保留原经济阅读、授权分组引用、期间与筛选，趋势聚焦显示准确时段值，专题仍取整个本次阅读期间。来源断开、权限不足及期间完整性未知保持可见；普通文字继续使用原 13px token。近期运行与费用列表默认折叠，展开后仍保留原分页与切换。

固定 Node 22.23.1/npm 10.9.8：Overview/App 定向 94 项、全前端 38 文件 555 项、`check`、正式 `build` 及精确 dist 清单全部通过；清单 SHA-256 `fb094f250346f751bc17c66125d68987508d097b295c8addd4ba058213f326e3`。本轮只有 Local 源码、测试与构建证据；原 61712 预览及真实浏览器视觉由总体另行复核，本任务未操作服务、账号、ECS、推送或发布。

---

## 2026-10-10 A「专业观测台」本机预览复验通过，范围仍为样板

总体在原 `https://127.0.0.1:61712/` 加载产品 `da46e00` 的 `index-CuzPbMyN.css`／`index-C-Bxaj02.js`，用原合成账号与 PG 完成最后浏览器复验：从列表选 briefing、从左轨选 restricted，详情顶端均为 0、焦点在详情、临时 `minHeight` 已清空；展开完整运行后由高 1902.65px 的详情切到 notes，加载后高 792.46px、顶端 0、临时高度为空，旧正文不再显示。合成工具返回实读并核验 53 字节；完整运行来源报告 4 次读取为 2 完成、1 失败、1 可选不存在，0 次写入，框架结束不等于业务完成。360px 下文档宽 345px，无横向溢出，菜单展开正常，并已恢复正常视口。

本轮实际看过总览、工作活动、费用页及手册的共享视觉；不等于全部 13 页、全部状态或深色主题验收，也不等于用户最终审美接受。固定 Go 1.25.12 的 `internal/webui` 检查与预览 harness 编译由总体验证通过；当前输出目录为 `/private/tmp/xi-ui-reading-20261009/browser-professional-a-ready-20261010`，沿原 label 在当前 macOS 会话中保持同一 61712 入口，旧预览均按精确 stop 正常退出并保留日志。产品 dist 清单 SHA-256 `f8619a9f5f6b67b376573069552edbeb955fc6b57a4cd131c63171c8faeb318c`；无 GitHub 推送、ECS 或发布。详情与复盘见[执行记录](EXECUTION-RECORD.md)顶部。

---

## 2026-10-10 统一活动选择落点，等待最后浏览器复验

总体在原 61712 加载 `779d18b` 后实测左轨切换详情顶端仍为 −158px，且临时最小高度会留在完成后的详情中。本地统一列表、左轨、运行分类和原事件选择：先清空旧详情／已核验正文并暂留原容器高度；新详情或读取错误到达时先释放高度，再把详情顶端滚入视口并聚焦。再次点列表中的同一事件仍直接定位，不重复请求。没有保留旧正文或改变撤权、过期及请求代际保护。

固定 Node 22.23.1/npm 10.9.8 下，前端 `check`、WorkActivity 运行／正文过期 2 文件 5 项定向测试和正式 `build`／精确 dist 清单通过。测试覆盖加载时旧详情卸载、成功或错误后临时高度释放和详情聚焦。dist 清单 SHA-256 `f8619a9f5f6b67b376573069552edbeb955fc6b57a4cd131c63171c8faeb318c`。本任务仅 Local；最后浏览器位置与窄屏效果待总体在原预览实核，未启停预览、推送或部署。

---

## 2026-10-10 同次运行切换的加载高度修正，待原预览复验

总体在原 61712 预览加载 `12fe11c` 后确认列表首次及同事件再次定位正常，但从左侧轨道切换到另一事件时，旧三栏被短加载态替换，视口跳到下方活动列表（详情顶端约 −905px）。本地切换前测量详情容器高度，并在当前详情容器上保留最小高度以避免加载时骤减；旧事件详情及已核验正文仍立即清空，三个同次运行切换入口共用此路径，不保留旧敏感正文。`activity-detail` 网格内容从顶端排布，避免占位高度拉伸返回按钮。未改数据、权限、过期和分页合同。

固定 Node 22.23.1/npm 10.9.8 下，前端 `check`、WorkActivity 运行及正文过期 2 文件 5 项定向测试、正式 `build` 和精确 dist 清单通过；加载高度与旧详情清空断言已加入现有运行测试。dist 清单 SHA-256 `b22b64deebaec5afd64879bc186c0a73398b63cf1360b5a121b344f4d99395ad`。这是 Local 验证；切换后浏览器视口与新详情可见性尚待总体在同一预览复验。本任务未启停服务或做外部写入。

---

## 2026-10-10 A 候选首轮浏览器反馈的本地定向修正，待原预览复核

总体在原 61712 预览实际加载 `8f887d9` 后，反馈列表选择详情没有进入视口、模型构成卡过高、活动记录偏疏。本地仅修这三处：每次从列表点“查看工作过程”都把详情滚入视口并聚焦（包括再次点已选事件）；同次运行内部切换沿用原选择方式，不再次触发该滚动；模型卡合并重复标题并压紧行距，保留名称、请求数、份额、金额和比较口径；活动记录的时间与执行身份同排，宽度不足可换行，来源独占下一行。筛选、API、权限、正文和来源证据语义未变。

固定 Node 22.23.1/npm 10.9.8 下，前端 `check`、Overview／WorkActivity 2 文件 37 项既有定向测试（补充详情滚入视口、焦点、同事件再次选择和内部切换不强制滚动断言）、正式 `build` 与精确 dist 清单通过。新 dist 清单 SHA-256 `a68119bad1659c379d51c5538ccc2689f33071fa57cfaee5732b80758b0c0806`；手册与共享 token 未改，沿用下节已验证的生成物。此为 Local 代码和构建证据，原预览的最终宽窄屏视觉、定位及溢出仍由总体复核；未启停预览、推送或部署。

---

## 2026-10-10 A「专业观测台」本地视觉候选，待原预览实际复核

用户选定 A 构图。本地仅调整前端外壳、总览和工作活动呈现：浅色共享 token 与左栏导航／右侧紧凑工具栏；总览把原筛选收为工具栏，四项跨业务指标置于轻边框摘要带，趋势与模型构成同排、用途和费用贡献在下一行双列，活动列表按表格密度阅读；工作活动详情宽屏为同次运行入口、当前活动／正文、来源上下文三栏，窄屏依序单列，完整运行汇总与分类保留在展开区。原筛选、统计口径、独立当前队列、失败／可选缺失／未知、来源报告与独立核验及正文读取路径不变；未硬编码样稿数据。13px 普通文字继续沿用，手册重建继承共享浅色 token。

固定 Node 22.23.1/npm 10.9.8 下，最终前端 `check`、App／Overview／WorkActivity 4 文件 96 项定向测试、正式 `build`／精确 dist 清单通过；development-d 手册重建、共享 token 前缀、5 个锚点、2 个本地资源与 `/executions` 返回路径静态核对通过。改布局后旧运行测试因来源字段由单行转为右栏独立字段失败，改为核对同一字段和值并展开原运行汇总后，分页回归通过。当前 dist 清单 SHA-256 `c791ba8ee912f65a2bf2df248c2865c00ab593564e83000019f00bc1209e34e2`，手册 source digest `sha256:1ac0e7603c648b9ad883642baebd9c285ca509203826475b89267eacb903e247`。此为 Local 源码／构建证据；总体负责同一 61712 预览更新及桌面、窄屏的实际构图与溢出核查。本任务未启停预览、未碰后端／账号／ECS，也未推送、PR、签发或部署。

---

## 2026-10-10 普通文字按左导航 13px 收敛：本地实现与浏览器复验完成

按用户新决定，以现有 `.nav-item` 的 13px 为普通文字基准。`--type-body` 是唯一普通字号 token，正文、说明、标签、表格、控件、状态与技术正文中的原 12/13/14/15px 及相对字号归到该 token；全局 `small` 同步。离线手册正文／代码／表格／页脚亦使用它。`h1`／`h2`／`h3`／`h4` 等标题、指标数字、导航目录层级、左栏底部登录卡片、图标／标记及打印附加链接字号保留原层级；特别以独立 `--type-subsection: 14px` 保住通用 h3/h4，不随正文缩至 13px。无功能、DOM、登录、权限、数据或版本变动。

固定 Node 22.23.1/npm 10.9.8 下，前端 `check`、总览／策略／App 3 文件 99 项既有测试、最终 `build` 与 dist 精确清单通过；左导航继续 13px，左栏登录卡片维持 12px；development-d 手册正式生成，token 前缀、本地引用、锚点及产品内 `/executions` 返回路径静态核对通过。dist 清单 SHA-256 `e5d80ea00f1bce2562d668f619223524c4ba3868f600a7870967d5173e7d2968`；手册 source digest `sha256:8cf9cc96e4cf4796b8a606e058c49b0ebf3fc79ac03acf7c192d01d3425f57ac`。产品提交 `3a12979a7a0d0abf102e8e30fc933bc82f43552a`；总体已在同一61712的正式handler与原受限PG夹具中加载 `index-DIM6YJ_m.css`，实测有数据总览、活动列表/详情、费用页及离线手册的普通文字均为13px；总览标题22/16px、指标26px，手册标题22/20/16px及目录13px保留。总览与手册360px时文档宽345px，无横向溢出；重置桌面后回到总览。Go1.25.12嵌入资源测试通过。原预览按stop正常PASS退出，新输出 `/private/tmp/xi-ui-reading-20261009/browser-text13-20261010`，沿原launchd标签保持运行。未改认证期限、账号、ECS或真实流量，未推送部署；本轮没有重复上一版全站各状态验收。

---

## 2026-10-10 全站视觉尺度与手册本地候选，限定范围浏览器复核完成

本地当前批在原 FPV17/schema45 候选上收敛视觉，不改功能、授权或版本：保留左导航 13px，以 22px 页标题、16px 分区、13–14px 正文／控件、26px 关键指标和至少 12px 辅助文字统一总览、工作活动及旧调查／执行／复核／连接等共享页面；总览保留顶部跨业务摘要，下面连续分为使用与费用、运行与数据活动、待关注与复核，复核待办仍是独立当前队列。后续增量补齐返回控件的共享样式、无专属样式的 h2/h3 缺省层级、正文策略短字段最终双列与顶部对齐、会话撤销按钮内容宽度，分别见 `adaee7f4c688082c056576e303aaddf14c6b7cc1`、`1b9bb8ede9647bf8693c5081ad264ea0b75e0713`、`2cf1e6b6ed4a6a82402185f2ae45464d5c6ffec1`、`f3342712208847a84202b4631bc5b020c5e85016`。手册生成器读取同一 [design-tokens.css](../../frontend/src/design-tokens.css)（含深色变量）并纳入生成摘要，保留 development-d 内容、离线资源及正式 `/executions` 返回入口。当前 dist 清单 SHA-256 `fafa7f806fad13520960f3046026fa932140419206783f5d1827230f78b1ea63`；手册 source SHA-256 `88c08ac3f09d8c87d08ba24e6c2a52d76bfa61d2b67aa73628c022c7debe728d`。

固定工具链下前端 `check`、38 文件／552 项测试及构建通过；后续 CSS 修正定向测试 2 文件／64 项、最终 `check`、`build`／精确资源清单通过；development-d 手册正式生成、离线链接／锚点／版本及共享 token 检查通过。总体另完成 Go 1.25.12 的 `internal/webui` 全测。原 61712 本机预览按可用状态实看总览／用量／成本／运行／活动，以及正文、执行查询详情、队列／案例／发现、访问／身份／连接和手册；广泛覆盖首先基于 `ce9847…` 资源，随后基于 `891c…` 定向确认返回按钮 13px／36px、无 UA 默认边框，共享 h2/h3 为 16/14px，会话按钮宽 104.83px。最终 `fafa7f80…` 清单的 `index-BDKVi2nu.css` 已实际加载：正文策略桌面双列，select 36px／input 37.5px 且顶端对齐；360px 转 271px 宽单列、控件 44px 高，document 345px ≤ viewport 360px，无横向溢出。预算仅无权限态，案例／会话／发现仅空态，对比仅初始表单，连接设置仅缺控制器错误壳；深色及上述页面非空／成功态未验，不能称全功能、全状态或用户已接受整体视觉。无 CI、Target 或 Production 新证据；未改认证 TTL、ECS 或凭据，GitHub 推送／发布继续暂缓。详细证据边界见[执行记录](EXECUTION-RECORD.md)顶部。

---

## 2026-10-10 上午：本机体验入口已改由当前用户会话托管

原临时 test 进程退出、61712 曾连接拒绝，退出原因未知；随后同一候选沿当前 macOS 用户会话的 `gui/501/com.foigent.xi.visual-preview-20261010` 继续运行。最终视觉复核输出为 `/private/tmp/xi-ui-reading-20261009/browser-visual-reviewed-20261010`，地址仍为 `https://127.0.0.1:61712/`；原合成账号与 PG 在本机使用。该 preview 只维持当前登录会话，没有 KeepAlive、登录项或开机自启承诺；收尾仍按现有精确 stop／bootout 路径，不用旧 session 52249。启动期 Python expat 和包工作目录错误已纠正并留日志；未改认证 TTL、ECS、凭据或会话策略。

用户继续指出业务分区、左右视觉重量和手册割裂；两页样板可用不代表视觉方向已被接受，整体方案待讨论，发布继续暂缓。原全产品/深色主题未结算。完整新事实与建议在PRIVATE_PERSONAL_ARCHIVE第47份§10、第61份当前段。本节覆盖下方已过时的本机进程目录状态。


## 2026-10-10 总览与工作活动视觉样板已完成本地浏览器复核，待用户审美反馈

本地产品提交 `0461b501f45bb533d4db207840fcc24b7e52323e` 调整总览和工作活动列表／详情的视觉层级；1920px 复核发现的贡献卡片说明与按钮挤在同一行，由窄修正 `ee1cfa6feda3d4eb77c56fc6e7d09c74269c3121` 修复。最终 dist 清单 SHA-256 `8f8bd17b89f42b34b4cd327a412d47de89506198f6d59726eae76ccd9d29b185`。API、授权、来源分组与正文读取逻辑未变。固定 Node 22.23.1/npm 10.9.8 的前端检查、原 552 项全量测试、结构变更后 47 项定向测试及最终 CSS 修正后的总览 35 项定向测试和构建通过。

总体在原本机正式 Go handler＋PG16 受限角色中，以 Chrome 实际核对总览 1440/360/1920px、活动列表与详情 1440/360px：24px 页标题、18px 分区、36px／14px 主要控件，无文档横向溢出；工作活动完整展示 4 次读取的完成／失败／可选缺失分型及 0 次写入，53 字节正文按钮实读并通过摘要核验，键盘焦点可见。最终 CSS 资源在原 61712 样板重启后实际加载，1920px 全页确认用途和费用贡献说明、按钮分别成块且间距 12px。浅色主题已看，深色主题未切换核验，全部 13 页的统一验收未因此完成；**本地样板可看不等于用户已接受审美**。等待用户反馈后再决定是否推广，GitHub／CI／发布仍暂缓；浏览器事实与运行边界见[执行记录](EXECUTION-RECORD.md)顶部。

---

## 2026-10-10 本机人工验收入口已恢复

原自动测试等待 30 分钟后退出，已改用同一正式 handler 的显式人工模式，地址为 `https://127.0.0.1:61712/`，保持到本轮验收完成后通过原 stop 标记关闭。10 项地址/模式正负用例通过，实际受限角色和固定监听已核实；用户处理证书后已完成总览/使用页导航刷新、活动与正文、三种总览宽度及执行查询/案件空态的实际浏览器核对。原合成只读账号已重新登录，入口为用户体验保持运行；本地账号不等同ECS账号。产品 UI／dist 未变，未推送或部署；原因、准确输出目录和收尾方式见[执行记录](EXECUTION-RECORD.md)顶部。

## 2026-10-09 当前入口：工作台层级与用途导航本地候选

- **准确源码：** FPV17/schema45 候选中工作台层级提交 `65a6a340fdd2d9ac56170147cc94c28d537064b2`，后续工具链和活动标题 key 修正提交 `6b85939435dfd7935a24a6f38bd2f14f8f649942`，后者 tree `6319f3fd316fa841932cae370bf896ee4de3deb8`。修复总览预设未授权 `purpose` 导致使用页 403、未提供用途维度却易读成 0/19 的误导，并调整总览／运行／执行查询／案件／费用首屏；活动仅按准确来源＋显式 run_id 汇集当前页，同 event_ref 的不同来源标题不再复用 React key。设计优先级见[设计修订](../design/A-C-UI-SYSTEM-V1.md#10-shared-workbench-hierarchy-amendment--2026-10-09)，逐项差异见[执行记录](EXECUTION-RECORD.md)顶部。
- **Local 证据与防复发：** 使用现有 wrapper `/private/tmp/xi-ui-reading-20261009/toolchain-bin` 在逐条命令的局部 PATH 核实 Node 22.23.1/npm 10.9.8；`npm run check`、`npm test`、`npm run test:coverage`（各 38 文件/552 项通过）、`npm run check:openapi`（100 必需路径）、`npm run check:licenses`（195 锁定包条目）、`npm run build` 和 CI wiring 检查通过。dist 清单 SHA-256 `230ad479d4840d9466cc94f9e6068f7b0a19b292a6f692be5c12ae88baa9afee`。此前直接用 shell 默认 Node 23.11.0/npm 10.9.2，是我未查到并应用已有 wrapper；现在四个前端脚本的前置步骤均从 `package.json` 核对精确版本，错误工具链在测试／构建前实测拒绝，CI 前端 job 在 `npm ci` 前安装 `packageManager` 声明的 npm。PG16、正式 handler 浏览器、CI、Target 均不由这些 Local 检查证明；无推送、发布、部署、凭据／权限或模型流量操作。
- **未完成的产品边界：** 缺真实用途供数时只能显示未提供，不能自动归因；runtime→工作活动反查、人工比较录入及授权角色页面未在本批实现。现有工作活动→runtime 只接受当前修订的准确 UR 请求标识关系，运行资源面仍限合成内部记录。本批不宣称全部 13 页已经对齐。

---

## 2026-10-09 当前入口：前批 reader 正文已验收；FPV17 工作活动读取仅本地候选

- **主线与前批终态：** 只读核对 GitHub `foigent/x-insight` main 为 `05a36eda4ecd8dec79173a8c1e111c680d1d907c`，[PR118](https://github.com/foigent/x-insight-private-history/pull/118) 已合并；本地 `origin` 是旧 checkout，GitHub remote 名为 `github`。第61份当前事实源的最新 reader 段记录：原账号页面对 run `07c1a367-acaf-413b-b0d6-e4550739663b` 与原 run `b10d9149-9818-4268-8685-e344ae48504c` 的 12 份不同正文实际按钮读取、字节数及摘要核验已完成；前批累计 18/20 次供应商调用、保守费用计算界 ¥4.354599/¥10，最终供应商账单未核。这一完成不代表本批源码已部署。
- **本批候选：** 本地分支 `codex/xi-work-activity-reading-20261009` 以该 main 为基线，产品及 FPV17/schema45 元数据提交为 `5cefc8942f17b221430980571fdeb34243fdf86d`。工作活动独立于经济事实展示，同一来源范围内的运行汇总/分页、可选缺失与失败分型、执行身份和任务发起人边界、正文与 runtime 返回均有定向验证。隔离 PG16 的数据库与正式 TLS HTTP 测试通过；合成账号的真实页面验收在 360/1440/1920 宽度完成正文按钮及导航检查，harness 和 PG16 均正常停止。详细测试日志、摘要和四项复盘见[执行记录](EXECUTION-RECORD.md)顶部。
- **交付边界：** D profile 配置与矩阵现为 `0.2.0-dev.fpv17`，保留 schema45 并新增准确受管 FPV16 来源；干净树 `build-signed-release.sh --profile=development-d --dry-run` 仅通过元数据/受保护运行时预检，未构建或签名。正式同版 FPV16 替换会被 `upgrade --check` 拒绝。现已在既有 `fresh_install` CI 中接入独立 FPV16→FPV17 候选：重建并验签 CI 专用 FPV16 包，保留原 UR 夹具在线执行正式升级，检查 `--check` 无副作用、schema45/密钥/历史/游标/授权、升级后原正文读取和新来源继续采集。该 Linux 作业尚未运行；同一冻结 commit 的签名整包资格、获批 Target 只读 check 与升级/浏览器验收仍待后续授权和证据。本轮无推送、正式签发、真实密钥或 Target 修改；现有 FPV16 Target 身份来自既有执行记录，未在本轮重新读取。

以下 10 月 9 日条目保留当时前态，不能替代本节当前结论。

---

## 2026-10-09 当前入口：Flash 真实工作链已读回，PR116 已合并；插件升级持久化后失败修正待交付

- **PR116 源码边界：** [PR116](https://github.com/foigent/x-insight-private-history/pull/116) 已合并为 main `b05c37413fb3ae7803608a7f47f020dc5b93ce70`，tree `cb928de87285e192d4e6a4955826e52978a45f27`。PR 精确 head `990d277d15213f4a9c576d5414f6b04850d206f6` 的[适用 CI](https://github.com/foigent/x-insight-private-history/actions/runs/37816733593)成功，同树 main [CI](https://github.com/foigent/x-insight-private-history/actions/runs/37820732845)成功。源码合并不等于 M4 采用。
- **本次原生反例与防线：** M4 首次升级的原生 install 返回 saved+failed；主任务脱敏读回显示 `plugins.load.paths=[旧目录,新目录]`、`plugins registry --json` 的 persisted/current `installRecords['xi-work-events']` 均指新目录，但所选插件行仍是无安装 owner 的旧目录，故 `plugins inspect --json` 省略 `install`。旧安装器据此误报 `existing_plugin_source_conflict`，不能把它当成未安装而再次 install。本次后续源码修正独立读取原生 registry 安装记录，严格核对同一插件身份、两侧记录、原／目标路径及局部 stale 过渡态；仅在记录仍指旧源时调用原生 install。修正后的模拟反例使旧实现在恢复时失败、新实现在相同前态下跳过重装；原安装器目录 CAS 与完成态检验保留。脱敏现场为 `/private/tmp/ur-deepseek-current-flash-20261008/m4-native-registry-after-failed-install.json`；本地源码和 CI 证据不能替代 M4 resume 与 Gateway 新事件回执。
- **M4 后续读回与输入错误：** 总体的 `/private/tmp/ur-deepseek-current-flash-20261008/m4-xi-plugin-upgraded.json` 表明原 M4 对同一 c783 包的正式 resume 返回 `activated_waiting_for_events`，选中源／索引均为新目录，原身份、17 个 Agent 和其他配置保持。其后唯一验证 run `51e1d47d-d72e-4577-9a20-faf071d3ae78` 已 failed／无 active；脱敏 history `/private/tmp/ur-deepseek-current-flash-20261008/m4-history-plugin-upgrade-metadata.json` 显示三个显式 `optional:false` 的原生 `read` 均在参数校验被拒，`optional:true` 的缺失读取正常返回，原输入／输出文件未变。严格读取应省略 `optional`；XI 只读回执 `/private/tmp/ur-deepseek-current-flash-20261008/xi-plugin-upgrade-outcome-readback.json` 确认该 run 收到 25 个事件、15 个已接受正文和 2 条 UR 关联，其中三条 `resource.read.failed`、一条 `resource.read.not_found` 及 `task.failed`；这证明新事件接收，不证明严格读取成功或正文浏览器验收。

- **前一轮运行事实：** 总体在原 M4 OpenClaw／`xi-acceptance` 上验证新 Flash 成功续轮 run `20cfd856-9053-4f15-907c-43062c260648`，截至该轮整批新增供应商调用 6/20；本次成功 run 的两次 UR 请求均返回 200。XI 自动收到该 run 的 16 个事件、8 个正文和 2 条准确 UR 关系。原 reviewer 已实际读取工具返回 179 B 和同一请求的 `provider_request` 22,713 B。对应只读本地回执为 `/private/tmp/ur-deepseek-current-flash-20261008/m4-native-result-continuation.json`、`ur-flash-outcome-final-readback.json`、`account-recovery/xi-history-readback.json` 及 `xi-browser-body-final.json`。较早的“DeepSeek 无路由”只描述 10 月 7 日前态，不再是当前 Flash 路由结论。
- **本地修正与边界：** PR115／PR116 均已合并；下述 10 月 7 日记录保留其当时源码、CI 和运行边界。PR116 的八文件改动已交付任务终态、可选缺失文件资源事实、页面名称和现有受管插件的显式原生目录切换。此次 M4 首次采用遇到上述新反例；总体已另行完成正式 resume，并由 XI 回执确认后续失败 run 的新事件接收；本 PR 源码尚未在 M4 运行。旧历史事件不改写；Target 当前状态不由本轮源码修正确认。
- **PR116 首轮漏检与入口：** [首轮 CI 37813137149](https://github.com/foigent/x-insight-private-history/actions/runs/37813137149) 的前端资源比对和签名资格因 `WorkActivityPage.tsx` 改动后未提交同步生成的 `internal/webui/dist` 而失败。推送前实际只运行差异、受保护运行时和定向测试，没有运行前端 `npm run build` 后的 `git diff --exit-code -- internal/webui/dist`；后者是现有 CI 的正式资源比对入口。PR116 后续以固定 Node 22.23.1／npm 10.9.8 和当前锁文件重建资源，最终准确 PR/main CI 已通过；首轮失败仍保留为历史失败证据。
- **PR116 原生升级反例：** OpenClaw 2026.9.5 的 `plugins install --link --force` 将新目录追加到 `plugins.load.paths`，不替换旧目录；同 ID 的两个显式路径按顺序选中旧源。原测试只改安装索引的 `rootDir`，误把索引变更新等同于加载源切换。PR116 分开核对 `plugins inspect --json` 的安装记录和选中源，在确认新安装记录后以原生 CAS 替换旧路径；测试覆盖追加前态、丢回复、并发冲突、第三来源和回滚。但这仍遗漏“安装记录已保存、旧源胜出、`inspect.install` 缺失”，由本次修正覆盖。`inspect --runtime` 只在 CLI 进程导入插件，不能单独证明运行中的 Gateway 已采用新包；需原生 reload 回执及后续新事件证据。

下节是 10 月 7 日的历史前态，不作为当前路由或插件状态。

---

## 2026-10-07 历史前态：M4 原宿主单 Agent 工作链与 PR115 源码合并

- **实际工作链：** 复用 M4 原 OpenClaw 2026.9.5、原 UR Key102／org2／project86；本批仅将 `xi-acceptance` 选为 XI 受管 Agent，新增 XI 插件为 `xi-work-events`。原 16 个 Agent 保持，本机共 17 个 Agent。无需 ECS 专用模型 key 或第二套 OpenClaw；总体已移除 ECS 上额外的 OpenClaw。GLM 已有 7 次真实供应商调用，文件结果及 reviewer 正文经实际核验。DeepSeek 现网为无可用路由，不能记作供应商拒绝；UR 本地修复的外部采用待独立决定，本阶段不增加付费请求。
- **代码、CI 与运行分层：** [PR115](https://github.com/foigent/x-insight-private-history/pull/115) 已合并到 main `83a16a54ba31c244cd6d5e1986d842d904ac3888`，tree `a10ee2105e68a5ae3127336234ecdaa42e467b36`；PR 精确 head `e6171cd450f34c3eb4b386f48602f4f80eabc777` 的[全部适用 CI](https://github.com/foigent/x-insight-private-history/actions/runs/37610953975)成功。该 main head 的原生 [CI 37614771582](https://github.com/foigent/x-insight-private-history/actions/runs/37614771582)整体 success：分类、签名资格、新装／旧装资格及 Backend Tests 成功；Frontend、Backend/API、PG16 rotation、FPV9／FPV11 按路由 skipped。合并仅是源码交付，Target 仍是原 FPV16 安装，M4 仍载入旧 `27a5` 候选；该插件缺本次 lifecycle 等待与 413 分类，且安装器仍拒绝把已有插件切到新的不可变目录。
- **正文边界：** 总体另行修复 Target 的精确 NGINX 正文入口后，新的一份 35,784 字节 `model_input` 被接受；PR CI 的新装和旧装两模式均以真实 NGINX 验证 16 KiB／32 MiB 匿名请求到 XI 为 401、32 MiB＋1 字节和普通入口 16 KiB为 413。匿名 401 不是 32 MiB 正文托管证明；原先八份缺失正文不恢复。原 reader 浏览器原文展示仍未验收。
- **下一步边界：** M4 插件更新需解决既有不可变目录冲突，并另取安装及运行回执。DeepSeek 路由、reader 浏览器验收分别沿原授权和独立决定处理；不得从 PR 合并或 CI 成功推定部署、插件升级、旧正文回填或完整双模型链。过程和复盘见[EXECUTION-RECORD](EXECUTION-RECORD.md)顶部当前条目。

下节是当天较早的 Target 恢复前态，已由本节更新。

---

## 2026-10-07 历史前态：FPV16/schema45 Target已升级，原连接已恢复

[PR112](https://github.com/foigent/x-insight-private-history/pull/112)的运行源码为
`f2b42d60ff8961c1216cbe54ce15008f4bbec1a9`／tree
`59d2444aa8c89734f727a50ff2c0dcb164ee94b0`；同树PR及准确main的适用CI／协议已成功。
主线实际通过签名发布资格和两条正式Linux安装资格；其分类跳过的作业由同树PR成功结果覆盖。
XI正式r2包 `sha256:e118b5754ee396b21be32db4b47f90d8252cd585ee6e673ca2e91f395ed098ee`
已验签，原实例以operation `20261006T223634Z-17c39ac28f348993` 完成FPV16/schema45升级。

原安装 `xci_khXsqM6fp6PzPAbV5VDAAw` 经XI／UR正式页面同scope恢复；XI恢复operation
`xcr_W4PBgwe2Cr_BNENdTdsJ7w` committed，原控制身份保持，新token有效至
`2026-10-07T22:44:46.898667Z`，旧token已撤销。控制器自动启动worker；原project86八条stream
active，C legacy_pending=false、10份正文已接受；新获批project87自动active。原历史与受保护配置
保持；原reviewer经正式HTTPS API读回1817字节正文并核对摘要，尚非浏览器原文展示证明。
本轮UR／XI两条临时SG规则及XI UFW规则已撤销，其他规则保持。

这关闭当时的原Target升级和原连接恢复阶段，不等于完整客户工作链：截至这条较早记录，尚无新模型请求、跨24小时Target连续性
或真实OpenClaw双模型文件与浏览器验收。后续 M4 原宿主复用与 GLM 实际结果以顶部当前入口为准；
原project87的模型授权仍待既有Sponsor决定，不以 project86 的既有 Key102 推定其权限。
签发首次时间参数错误及r2修复、准确Target回执和剩余证据边界见[EXECUTION-RECORD 当前条目](EXECUTION-RECORD.md#2026-10-07--fpv16schema45-target升级与原连接恢复)。
跨项目授权和操作范围仍以总体第61份记录及已批准操作单为准。

长任务完成时执行[复盘与完成步骤](AGENT-PROTOCOL.md#long-task-completion-and-retrospective)。
下列带日期条目是历史证据，不作为当前环境或待执行命令的默认来源。

---

## 2026-09-24 A0 r2 测试诊断补丁已精确应用，Target 未运行

- 按总体独立审阅后的明确派发，已将 `/private/tmp/xi-a0-create-probe-20260923-r2/candidate.patch`（SHA-256 `66e91af55956aa0dcc898d9109c27725a3ee61191a2b221ce2d407790019ca72`）应用到本 source。应用前核对两文件 preimage、新文件不存在、完整补丁摘要；应用后两文件 postimage 全部吻合，同版已交15个实施文件摘要全部不变，其余 WIP 保留。
- 复用该精确 r2 字节的本地3项顶层纯测试 PASS／0 SKIP及 linux-amd64 测试包编译 PASS；本轮未重复运行，补丁及交接差异检查通过。未修改产品权限、schema、FK、性能门槛或全局PG配置，未新增诊断或性能优化。
- **真实 PG／Target 单次诊断尚未运行**；由总体安排原640MiB隔离窗口，沿下方既定选择器、500k seed、一次30万成员Create、同PID计划/等待采集及原生清理。下方“候选未应用”是此前准备记录，本节更新其应用状态；仍不构成A0性能通过或完整FPV8制品资格。本任务未访问ECS、读凭据、启停服务或执行负载。

---

## 2026-09-23 总体 Target 回报与 A0 一次真实创建诊断准备

- **第1项 Target 边界更新**：总体回报 r29＋原六文件 `29def430…` 的真实 db6／API8 组、固定 Node22 均通过、0 SKIP；base digest及数据库名字/OID不变，测试容器已停止。该结果由总体执行，本 XI 任务未重跑或独立连接 Target。它关闭该六文件的定向回归，不等于完整 FPV8 制品资格；额外 CLI/手册/元数据与正式新账号整链仍须对应同版证据。体验环境保持常驻。
- **A0候选仅测试、未应用**：`/private/tmp/xi-a0-create-probe-20260923-r2/candidate.patch`，SHA-256 `66e91af55956aa0dcc898d9109c27725a3ee61191a2b221ce2d407790019ca72`；两文件仅为既有 performance 夹具的小分支及新增 `workbench_create_hotspot_postgres_test.go`。前态／后态在 manifest.json，最低方案、前置、量级与选择器在同目录README.md。已交15文件保持冻结，无产品权限/schema/FK/门槛或全局PG配置变化。
- **最小支持路径**：复用已验证PG16.14会话LOAD auto_explain→NOTICE、pgx trace及原生一次性数据库工厂。昂贵seed前核SELECT1同PID计划、log_triggers支持和只读等待可见性。保留原500k seed及20个小visibility检查，在20×300k前分支，只创建一次30万成员；只在该Create会话启用log_timing=on，记录真实INSERT计划、两FK计时/调用次数、原phase observer和同PID 500ms等待样本，随后返回并沿原生清理。无20×300k、额外INSERT EXPLAIN、7万读者或600峰值。
- **证据与局限**：r2本地3个顶层纯绑定/分类用例PASS、0 SKIP，含缺失FK计时／Calls存在但Time缺失时保留原计划与7个新增绑定负例；linux-amd64测试包已编译，apply dry-run通过，真实PG诊断尚未执行。不是无开销观测或p95验收；首次大reading没有670万旧成员，不能回答增长／后期计划切换，500ms采样不能证明短等待不存在。缺少计划/FK/同PID等待证据则保留原始记录并失败，不扩张为逐行日志或新诊断框架。
- **五点复盘**：结果＝可审阅两文件测试候选；偏差＝本轮仅准备和离线验证，非远端成功；原因＝单独EXPLAIN不能绑定真实Create、旧样本没有SQL内部等待归因；改进＝官方PG16源码复核发现r1 timing=off不会输出FK Time，已保留并淘汰未执行r1；r2仅在单次Create启用计时并增加Calls存在/Time缺失负例，真实同事务计划与同PID等待对齐、失败前持续输出；下一步＝总体审阅后在原隔离窗口执行 `XINSIGHT_A0_CREATE_HOTSPOT=1 go test ./internal/db -run '^TestWorkbenchA0CreateHotspotDiagnostic$' -count=1 -json`，不同时设置原performance/read-hotspot/checkpoint opt-in。原2CPU/640MiB不变，seed已测约156–197秒，单次创建历史16–30秒，窗口为数分钟量级、仍受原20分钟内部期限约束；需原有磁盘/身份/清理预检。原5秒创建及600请求端到端2秒门槛保持。未访问ECS、启停服务、读凭据或自行运行负载。

---

## 2026-09-23 第1项实施：29def430 已应用，FPV8 本地源码完成，Target 验证由总体安排

- **结果／授权**：按用户确认57六项计划后的总体实施派发，在唯一 `source` 上核对六文件完整 preimage、新文件不存在及补丁 `29def430d4764b1d5b50b60ff8b1ece8f2e364912e88d86a2eadd5836f661450` 后应用；全部 postimage 与已审阅 manifest 一致，其余 WIP 保留。两 DB 运行文件保持冻结：`internal/db/review_execution_context.go` SHA-256 `977006a1ca55196ab028235539d2a993825fc227d3dac5ee0f432b2c7620a037`；`internal/db/workchain_case.go` SHA-256 `4a7d6e6e475c45984f2e042d7199783b11af7fb9746d3622c3405494ef2b5bac`。preview 与 Create 共用 `scopedCaseExecutionRequirement`，Create 最终检查及精确 C 覆盖每个 execution/as_of 的例外保持。下方“未应用”段落是实施前历史状态，现由本节取代；不改已归档候选字节。
- **正式账号／授权入口核查**：现有 `access generate-subject/hash-password/validate`、v3 账户配置和 `workbench-access apply --check/apply/show` 支持管理员配置普通 reviewer/reader；并非一条 CLI 自动建号，账户文件仍按既有 root-only 原子编辑及获准重启流程生效。目标数据须已正式登记／导入；账户配置不造数据。发现 `access validate` 仅统计旧四角色，未统计 v2/v3 五角色，现只增加对应计数字段，保留原计数、最小化输出、TTY 和 root 门禁。新增测试覆盖九种受支持角色、禁用计数、不泄露身份/hash及不写账户文件；不更改角色权限或执行实际账号／grant 写入。
- **手册补齐**：既有 `docs/manual/zh-CN/admin/10-workbench-access.md` 增补新人员、两侧精确 grant、check/apply/show、当前 revision 的 replace、v2 内容权限保留、阅读失效后重建、reader 写拒绝及重启后历史核验。目标执行 grant 与资源报告方 grant 分开；source_context/identity/cost 的新增可读范围须明确批准，不成为默认初始化授权。显式无执行关联和合法 C 例外保留，资源链路不冒充正文接通。没有新增权限平台或体验 helper。
- **版本／元数据**：沿 development-d 序列推进 `0.2.0-dev.fpv8`、`0.2.0-dev.fpv8/manual-r1`；同步 release config、compatibility matrix、开发手册、release notes、构建入口测试及生成 HTML。schema39、schema contract 摘要、API/receipt/content/resource 合同和升级前态白名单逐项不变；历史 rc13 与固定 FPV7 campaign 测试身份保留。本轮没有签发、tag、推送、部署或扩大升级兼容声明。
- **验证与复用**：原六文件按相同 candidate 字节复用既有覆盖判定 15 子例 PASS、前端15项 PASS（当时 Node24.19.0）、db/API linux-amd64 测试包编译证据，不重复运行或冒称当前全包验收。新 CLI/hostctl/access 定向11个顶层用例 PASS；生成手册同版/无外部依赖测试 PASS；Python 构建入口11项 PASS（隔离工具替身，只证控制流，含 dry-run 无写，不是制品资格）。四段 grant JSON 的字段能力与当前实现核对；HTML由现有生成器生成，CSS/icon 字节未变。手册生成使用现有 Node24.19.0，仅是本地文档生成，不是锁定 Node22 前端验证；未安装工具。新增CLI linux-amd64测试包编译PASS（exit 0，编译日志为空）。`git diff --check`通过。
- **准确增量／证据**：`/private/tmp/xi-preview-auth-implementation-20260923-r1/` 的 `applied-files.json` 列出15个实施文件的完整摘要；原六文件仍绑定 `29def430…`。额外9文件补丁为 `account-metadata.patch`，SHA-256 `22df237280884e26ccbd7fe092e3f1ddd864baa50022b8d3138da8b335887093`，精确前后态见 `account-metadata-manifest.json`／`preimage`；包括CLI 2文件、管理员手册、D配置/矩阵/说明/手册、构建入口测试及生成HTML，不含本交接。验证日志为 `cli-offline-tests.log`、`manual-test.log`、`build-entry-tests.log`、`cli-linux-compile.log`。补丁基线是原dirty WIP，不能对HEAD或已应用源码重复叠加。
- **偏差／原因／改进**：本机指定 Node22.23.1 不可得，旧缓存截断；未修缓存、安装或用Node24冒充。总体已回报ECS现有Node22.23.1/npm10.9.8/Go1.25.12并安排隔离真实PG，当前没有本任务独立执行的PG/Target结果。账号入口并非缺少新权限系统，而是已有角色计数与完整配置说明缺口，故只修现有CLI与手册；保持“role能力”和“来源字段grant”两个必要条件，并明确测试夹具初始化完整三字段曾掩盖本缺陷，新增用例在创建reading前固定缺权限，避免409漂移掩盖404准入问题。
- **下一步与停止边界**：源码本地实施完成；总体沿精确六文件验证真实PG及固定Node前端。体验56136保持常驻，测试56134按总体原隔离集群权限/清理合同使用，二者不能混用。本任务未连接ECS、读凭据、改账号/grant、启停或部署。PG／Node通过后仍由总体统一审阅准确候选及安排后续版本交付，不自动发布。最终正式新账号的普通人员工作链须绑定其配置回执、数据来源和实际登录/复核/读者拒绝/重启证据；本地CLI单测不替代该验收。

准确选择器（在总体认可的精确源码及一次性PG环境，不使用体验数据库）：

```sh
go test ./internal/db -run '^TestReviewExecutionContext(MissingFieldsDeniedBeforePreviewAndCreate|AtomicDurableReplayAndRestore|FailuresLeaveNoPartialRows|ResourceOnlyRemainsLegal|ExpiresDuringLockWait|EmptyFollowupUsesExistingFindingScope)$' -race -count=1 -v
go test ./internal/api -run '^(TestContentExecutionContext(I01WithoutBAtomicHistorySealRestore|ExistingCaseOriginsRemainLegalWithoutB|DeniedCreationLeavesNoPartialRows|PureCRemainsLegal|PreferencesRemainDenied|RetainedOriginRequiresCurrentGrants|EmptyFollowupForPureC)|TestReviewExecutionContextHTTPRejectsInvalidAndUnauthorizedWithoutWrites)$' -race -count=1 -v
# 正式grant配置的既有PG回归入口；已有相同字节有效证据可复用：
go test ./internal/db -run '^TestWorkbenchGrant(ControlAtomicRevisionScopeAndReaderFence|ContentDomainsCheckAndLegacyReplacement)$' -race -count=1 -v
# frontend目录，Node22.23.1/npm10.9.8：
npm test -- src/ReviewExecutionContext.test.tsx
```

---

## 2026-09-23 preview 执行关联权限一致性：候选已归档，未应用／未发布

- **产品问题与候选边界**：无 context/identity/cost 三字段权限、但有 details/runtime/resource 的普通 reviewer，带 `execution_context` 的资源复核曾 preview 200、Create 404。候选让 preview 与 Create 最终 case refresh 共用现有执行授权规则；保留 Create 的完整字段要求及 C 精确来源覆盖全部 execution/as_of 的例外，不以选中任意 C 内容放行其他 as_of。无 execution_context 的资源复核保持合法；已有 C 覆盖的相同 tuple 仍合法。仅 2 个运行文件与 4 个测试文件，无 API/schema/权限配置变更。
- **精确身份与既有归档**：源码仍为本文件所属 `source`，HEAD `3552fadffd6e5be72625e99fd890fa6192cea0d3` 的既有 dirty WIP；不得只按 HEAD 应用。PRIVATE_PERSONAL_ARCHIVE 59 既有 supporting 目录 `PRIVATE_HOME/Desktop/projects/PRIVATE_PERSONAL_ARCHIVE/library/reports/企业AI工作事实平台-目标拆解与验收-2026-09-05/supporting/20260923-retirement/` 内：`xi-preview-auth-candidate.patch`、`xi-preview-auth-manifest.json`、`xi-preview-auth-README.md`。补丁 SHA-256 `29def430d4764b1d5b50b60ff8b1ece8f2e364912e88d86a2eadd5836f661450`；manifest 含全部路径 preimage/candidate 哈希，新测试文件前态为不存在。临时完整审阅包 `/private/tmp/xi-preview-auth-20260923-r1/candidate-review.tar.gz` 含 preimages、候选与日志，SHA-256 `e18f8cb17411b4975543e598a7caf0b908b05fcbec937e626641f2671c840b54`。本次只回读归档及 preimage，确认六路径仍为补丁应用前态；未应用候选。
- **已验证／未验证**：复用已完成的 Go 1.25.12 本地覆盖判定 15 子例 PASS、前端 ReviewExecutionContext 15 项 PASS，以及 db/API linux-amd64 测试包编译成功、`git apply --check` 通过。本轮未重复测试。真实 PostgreSQL 测试尚未执行；前端实跑环境是 Node 24.19.0 / Vitest 4.1.10，指定 Node 22.23.1/npm 10.9.8 尚未验证；不能记为 CI、Target 或发布通过。总体已审阅两个运行文件并确认 Create 边界及 C 全 as_of 例外保持，仍不是部署验收。
- **体验可用已闭合，与产品候选分开记录**：总体最终回报：用户已明确批准固定合成 source/project 下两账号补三字段，正式两条 grant revision 1→2；resource + execution_context 的 preview/Create 均 200，assessment v2，reader 写入 403、GET 200，重启后 case_execution 关联及历史保持，r7 exit 0。已读取同目录 `xi-associated-review-verified.json`：`synthetic=true`、`passed=true`、2 个经济请求、同请求非空资源、case/finding 身份、assessment_version=2、case_execution_association/reviewer_login/reader_write_denied/restart_persistence 均 true、service_expiry=null；`body_content_connected=false`，不把该资源体验验收称为正文链路接通。精确 HTTP 状态、grant revision 及开发 server 仍为 `8f87345a…2a2` 来自总体回报，本任务没有重新执行 Target 验证。体验 service 常驻无到期；本地六路径 preimage 核验仍表明 `29def430…` 候选未应用。体验可用已闭合不消除低字段权限 preview/Create 不一致的独立产品问题；该候选继续待真实 PG／Node 22 验证，不自动应用或发布。
- **下次准确验证入口**：由总体在获准的隔离候选工作树与既有一次性 PostgreSQL 测试环境，先核清单全部 preimages，再按精确候选应用或 overlay；禁止用未应用的旧源码跑完后记为候选通过。不得将已有体验数据库作为测试夹具；无真实 PG／测试被 SKIP 不算通过。使用既定 Go 工具链，运行下列定向选择器。首条保留缺任一字段拒绝、零残留、合法 resource-only、失效／撤权／锁等待与既有 scope 回归；第二条保留 C 无 B 的创建、既有 case 多 as_of、历史/restore、当前 grants 及 HTTP 拒绝回归。

```sh
go test ./internal/db -run '^TestReviewExecutionContext(MissingFieldsDeniedBeforePreviewAndCreate|AtomicDurableReplayAndRestore|FailuresLeaveNoPartialRows|ResourceOnlyRemainsLegal|ExpiresDuringLockWait|EmptyFollowupUsesExistingFindingScope)$' -race -count=1 -v
go test ./internal/api -run '^(TestContentExecutionContext(I01WithoutBAtomicHistorySealRestore|ExistingCaseOriginsRemainLegalWithoutB|DeniedCreationLeavesNoPartialRows|PureCRemainsLegal|PreferencesRemainDenied|RetainedOriginRequiresCurrentGrants|EmptyFollowupForPureC)|TestReviewExecutionContextHTTPRejectsInvalidAndUnauthorizedWithoutWrites)$' -race -count=1 -v
# frontend 目录，锁定 Node 22.23.1 / npm 10.9.8 后：
npm test -- src/ReviewExecutionContext.test.tsx
```

- **停止／发布边界**：本轮交接完成即停止，不自动应用候选、补权、推送、构建正式制品、部署或启停服务。后续真实 PG／锁定 Node 通过仍需总体对精确候选审阅及相应发布授权；不能将测试通过直接升级为自动发布。只更新本既有入口，不新增文档体系。

---

## 2026-09-21 X1 内容入口与原阅读返回补正（Local 完成，下一候选待总体）

- **准确范围**：沿 `PRIVATE_HOME/.codex/worktrees/3a2b/X-Insight/output/xi-b-recovery-20260913/source` 的既有 WIP，本轮只修执行详情入口和 runtime→内容复核→案件刷新→返回的导航丢失；不改变 I01 metadata_only、内容合同、授权、API、数据库或源采集。ECS、统一候选、锁定工具链、正式浏览器及模型调用仍由总体负责。本轮冻结 J1 r2 测试文件未写入。
- **执行详情**：将“内容采集／本页不提供原文查看器”限定为“证据记录的采集模式”，明确它只描述当前固定证据快照；复用 ExecutionRuntimePanel 和正式 execution→request 精确关联，新增“交互内容”及 `view=contents`。沿原费用期间、来源与项目筛选，保持执行 as_of/evidence 与独立 runtime reading；清单和正文分步读取。A+B+C 与零 B 都沿 ContentPanel，不按同名 request 猜测关联，不扩大费用分母。
- **原阅读返回**：复用 history.state 中现有导航引用方式，保留 owner、reading_id、固定期间/筛选、时间口径、selected request_ref 和 detail view。历史状态不保存正文、清单、request 对象或权限。案件刷新后返回，先取当前 session 与原 reading，再经原请求列表的现有分页找回精确成员；不创建替代 reading，不以 B 观察接口代替成员定位。原阅读到期、授权变化、身份/期间不符、成员缺失时明确报错；只有用户点击“读取历史”才建立新阅读。正文返回后需再次显式读取。
- **Local 实证**：已有 Node 23.11.0 / Vitest 4.1.10，6 文件 150 测试 PASS，0 FAIL/SKIP；`tsc --noEmit -p tsconfig.json` PASS。覆盖 A+B+C/零 B、精确执行映射、两项目与固定期间继承、内容深链接、原关联 reading 重开、App 卸载重挂后从案件返回、跨页定位原请求、无正文缓存/默认正文读取、403/409/410、owner/期间/scope 变化、成员缺失、畸形历史及迟到响应失效；显式新阅读仍可用。App 复核/案件组件在导航用例中为隔离替身，该用例不是实际复核持久化或真实浏览器证据。首次新增用例的旧标签选择器和请求身份夹具错误已修正，原行为断言保留。
- **增量证据**：`/private/tmp/xi-execution-content-entry-20260921` 保存本轮 before/after、`increment.patch`、`delta.json`、frontend.log 与 typecheck.log；`successor.patch` 和 `successor-delta.json` 合并此前获准的 EOF 测试修正、页脚/手册文案及本轮两项修复，逐文件列出最早前态与最终摘要。已叠加旧 EOF/页脚的 source 应使用本轮增量；统一 successor 应按清单核前态，不能重复应用。原补丁保留。
- **EOF 与页脚边界**：EOF 修正只允许预发布撤权时明确零响应 EOF（或拒绝的 4xx），不接受其他传输错误、超时或部分 2xx；保留 hook 次数、当前 scope 拒绝和持久状态不变检查。该修正已本地 api 编译，通过情况仍须在总体下一精确候选记录；原无 B PG 曾由总体回报通过，不等于修正后重跑。页脚及对应手册生成 HTML 为“按当前授权范围展示资料”，手册生成与原 App 断言已通过。本轮未构建前端 dist 或改变远端。
- **总体下一候选的浏览器核对**：同一普通 reviewer 从费用的精确 I01 执行进入交互内容，核对固定期间/项目、同一请求四观察点，清单不取正文；显式读取后沿真实复核→案件刷新→返回，比较前后 reading_id/cutoff/期间/筛选/request_ref/contents，确认没有新 POST reading，正文需重读。A+B+C 和 I01+C 零 B 分别核对；对失效/撤权原阅读应显示失败，不能静默新建。沿既有获准环境和输入，不修改冻结 J1 混入旧 run。

## 2026-09-21 X1 接续：I01+C 无 B 的同一用户闭环与撤权负例（Local，PG 待总体）

- **范围与基线**：总体独占 ECS；本轮沿准确 source，仅改 `internal/api/content_scoped_retry_postgres_test.go`、`frontend/src/ContentPanel.test.tsx` 及本入口。未改已冻结 J1 `workbench_browser_postgres_test.go`，未改产品代码、合同、授权或 schema，未开监听、运行 PG、读用账户凭据或访问真实模型。旧 WIP 保留；本轮增量及前态在 `/private/tmp/xi-x1-no-b-20260921`，不替换总体已冻结的 r1 候选。
- **具体缺口与新增覆盖**：原 PG 已分别覆盖 C membership、proof/receipt/revoke，组件已覆盖 C-only 不探测 B；缺少同一普通用户把列表、实际正文读取、JSON 位置验证、持久复核和回读串起来的测试。新增 `TestContentScopedPostgresI01WithoutBReadAdoptReopenAndRevoke` 复用现有 HTTPS/原生 PG 角色 fixture，以正式 I01 mapper + importer role PersistEvents 导入与 C 同 source/instance/org/project/request 的经济事实，断言仅一条 I01、零 B 文档及零 B grants。同一 scoped reviewer、精确 source/project 的 human_review grant，经正式 API 读费用、建立零 observation 的 runtime reading、列出请求/冻结清单（不拉正文）、按需读取并比对长度/摘要、以返回的冻结引用选择 `/value`、走实际源字节 proof 后预览/创建复核、GET 重开原引用。重开时合成源设为不可用，断言零 source 调用；这是持久引用回读，不承诺来源不可用时还能取正文。
- **必要负例**：同一新增 PG 用例在完整正文已拉取后的第二次 capabilities 校验时撤 content grant，断言 XI 不发布正文；刷新 session scope 后，旧 reading/list/body/assessment 与旧 choice 的新创建均拒绝、不新增持久状态、不重新读源。既有四个 ScopedRetry PG 测试继续覆盖提交前/后 session、case、content grant、提交与回执发布到期、旧回执重试和当前授权；不复制这套负例。前端新增 scope-changed/unauthorized 两例：组件仍挂载，读取被撤销后迟到 Promise 返回，原文、结构化节点、采用控件与读取按钮均不复活。
- **本地实证**：Node 23.11.0、Vitest 4.1.10，三个现有前端文件 104 PASS、0 FAIL/SKIP；`tsc --noEmit -p tsconfig.json` PASS。Go 1.25.12 的 api/db 两包 `go test -c` PASS；实际纯 Go 8 顶层/43 含子项 PASS、0 FAIL/SKIP。PG 用例未在本任务执行。执行均用 `env -i`，Go 关闭代理/校验网络且复用已有依赖；Vitest 使用已有 `--configLoader runner --no-cache`，避免写共享 node_modules 的临时 bundle。第一次 bundle 启动因沙箱 EPERM 未执行测试；第一次类型命令误指定不存在的 tsconfig.app.json，已改用仓库实际 tsconfig.json 并通过。日志、`increment.patch`、`delta.json` 及三文件 before/after 快照在上述临时目录；不是锁定 Node 22.23.1/npm 10.9.8、CI、Target 或浏览器证据。

### 总体 ECS 精确 PG 入口

总体最新回传：冻结候选 `j1-candidate-20260921-r1` 已实际通过 `TestRuntimeContentPostgresFreezeDomainsAndZeroObservationGuard`（1 顶层）及四个 `TestContentScopedRetryPostgres*`（18 含子项、0 FAIL/SKIP）。证据为 ECS `/data/x-insight/validation/ur-xi-20260920/evidence/j1-candidate-20260921-r1/xi-content-db.result.json` 与 `xi-content-api.result.json`；这是总体执行回报，本任务未访问远端独立回读。上述未改变场景不重跑；先在总体下一精确增量候选中运行以下唯一新增选择器，沿既有环境校验、native role、日志与退出收口，不启新 runner。必须确认测试实际运行且无 SKIP，不能以编译、selector listing 或退出零替代。

```sh
go test ./internal/api -run '^TestContentScopedPostgresI01WithoutBReadAdoptReopenAndRevoke$' -race -count=1 -v
```

已通过的 RuntimeContent PG 选择器覆盖旧 reading/rev2 展示隔离、新 C-only reading 的 rev2 元数据、membership 不变、I01 无 manifest 资格、暂停 C 拒绝与旧 B reading 保持。新增用例的源为既有合成 HTTP source、C 用正式 Store 登记/入库，**不是 UR capture→CLI 或真实浏览器验证**。

相关既有精确名单如下；相同候选与有效证据可以复用，仅在 fixture/授权/候选变化需要时重跑，不因本条机械重复第一批：

```sh
go test ./internal/api -run '^TestContentScopedRetryPostgres(CommittedLossAndNewProof|RevocationAroundProof|SessionExpiryAtCommitAndPublication|CommittedReceiptStillRequiresCurrentAuthority)$' -race -count=1 -v
go test ./internal/db -run '^(TestContentReceiptRetryPostgresCreationClosureAndRevocation|TestContentIngestPostgresStaleBindingAndRestore|TestWorkbenchGrantContentDomainsCheckAndLegacyReplacement)$' -race -count=1 -v
```

### 普通浏览器的现有入口与核对步骤（未执行）

1. 沿总体既有正式浏览器入口及同一 scoped reviewer，从费用/使用打开本轮精确 I01 执行；核对 source/instance/org/project/request。进入“运行与执行”现有 `/workbench/runtime`，固定本轮期间和精确 source/project；“请求时间口径”选择“全部已知请求（混合时间口径）”。当前默认“已知进入时间”不包含无 B 的内容资格请求，不应为显示 C 伪造入场时间。
2. 选择该 request，确认“内容清单资格；无执行观察”、B observation 与相关运行分母为零，不请求 B observations/resources 以填补内容。必须独立证明本轮该请求没有 B 记录（不是只撤掉 B grants）；首轮 A+B+C 的同一请求不能充当此场景。
3. “交互内容”→“读取并核验正文”；对照 UR 本轮原始 manifest 的冻结修订、source_sha256、content_ref、保存长度/摘要及观察阶段。选择“采用第 N 项原文”时核对原 JSON Pointer/完整 SSE 事件范围；未知协议用保存字节范围，不猜 session、工具执行成功或文件版本。
4. 展开“从所选依据开始复核”，填写案件标题、调查发现标题、判断、原因和复核结论，勾选该精确内容引用及关系；“预览采用依据”→“确认开始复核”。沿现有 `/cases/{case_id}#{finding_id}` 刷新/重开，核对同一用户、原 reference+location+relation、原判断及版本；返回原阅读重读，不能静默建立更宽的新 reading。不得把正文抄进判断来替代保存引用。
5. 沿总体已批准 grant 控制撤 C，在读取中和已有引用两种状态验证：迟到正文/派生节点/选择全部清除，刷新 session 后旧 reading/正文/新采用均被 API 拒绝；原数据库历史引用不被删除或改写。若仅验证新读取拒绝，不能计为在途撤权通过。沿既有 fixture 控制，不改冻结 J1 来混入当前 run；无 B 输入或在途窗口尚未准备则明确留待下一精确候选。

### CC02—12 的剩余客户语义边界

- CC02/03/05：X1 只解释单个已核验保存表示中的消息、工具声明和正文内显式 call ID，不生成逐次资源访问；跨请求真实工具往返、重复历史计数、跨来源/项目同名 ID 的实际联合场景仍需源端输入和浏览器证据，不能用纯 parser PASS 关闭。
- CC04：七次真实脚本访问应沿原资源/事件来源呈现；本轮不重新实施第一批，也不以正文候选路径补出七次访问。OpenClaw 的实际来源接入仍独立。
- CC06/07：四观察点、attempt 与冻结 revision 的展示和引用已具备本地覆盖；流中断、取消、fallback/cache/改写真实捕获及旧版本回看仍需联合来源证据，正文摘要不等同源文件版本。
- CC08/09：本轮补无 B 与撤权的必要组件缺口；状态矩阵、真实普通用户浏览器、到期/删除/损坏和在途权限变化仍按真实结果记账，不将本地 mock 或本次 PG 编译计为通过。
- CC10/11：沿既有 C consumer/checkpoint/receipt、源不可用重试和 restore 测试复用证据；存储满、断开追赶、精确版本升级/回退、正文与元数据成对恢复仍属于对应联合/安装层，不由 XI 引用回读替代。
- CC12：此链仅 human_review；本地结构化显示不授予自动分析权。当前仍需保持未授权内容不进入分析器，获准分析的目的地/撤权/到期及注入正反例不在本次合成正文读链中关闭。

## 2026-09-21 X1 观察元数据及受限内容展示：Local完成，PG／浏览器待验

- **范围与事实源**：总体明确批准本 Session 的有界 X1 本地增量，实际恢复源码仍为 `PRIVATE_HOME/.codex/worktrees/3a2b/X-Insight/output/xi-b-recovery-20260913/source`、HEAD `3552fadffd6e5be72625e99fd890fa6192cea0d3`，在既有 WIP 上叠加。开工快照、前后哈希、相对开工字节的增量补丁和验证日志位于 `/private/tmp/xi-x1-observation-20260921/`。未访问ECS／SSH、启动产品服务、读取凭据、运行PG、安装依赖、改P3冻结夹具或UR源码；没有提交、推送、迁移或新台账。
- **同一C响应**：`RuntimeContentItem.observation`为可选展示扩展，含protocol、observation_point、attempt_id（可选）、content_item_id、occurred_at、capture_reason。现有查询按同一source_system_id/source_fact_id/revision取source_bytes/source_sha256，Hash＋DecodeContentManifest＋MatchContentManifestReference全部通过后才投影。非法原清单沿既有503 content_integrity_failed返回；不取最新版本，不从正文／opaque ID猜身份。provider必填attempt；client可显式提供合法attempt，缺省不猜补。该兼容条件已按总体指出的正式schema修正，不把“当前UR客户端未填”变成合同禁止。FrozenRef、Choice、正文头、membership、DBschema、权限及原恢复合同均不改。
- **有界展示**：一个纯解析模块处理明确源协议openai.chat_completions.v1、正式C0样例integration.openai.chat.v1、anthropic.messages.v1和openai.responses.v1的固定分支。Chat／Messages显示消息、工具调用与报告结果；Responses限已核对的消息／输入输出形状，未支持工具项留原文和缺口。没有正式观察元数据或未知协议时不按形状猜协议。局部声明关联按当前保存表示及JSON容器＋类型限定ID匹配，messages历史共享同一容器，不同choices隔离；重复、逆序或缺失关联不猜补，无跨请求session、独立执行或实际资源访问证明。
- **定位与限额**：JSON整节点直接沿既有json_pointer进入原ReviewStart，避免自行换算Unicode字节；纯JSON扫描只为拒绝重复键／非法Unicode及控制深度节点，不建立通用解析框架。SSE按原表示media_type解析完整保存事件，保留精确原事件byte_range，不拼接参数／回复，不把DONE或消息结束升级为capture complete；下载外层application/octet-stream不决定原表示类型。正文32MiB、文本预览256KiB、JSON位置验证1MiB合同不变；新增结构化预算为256KiB、深度64、节点4096、展示200行，SSE扫描4096行。超界／未知／部分内容保留原文和准确限制。参数中的JSON、脚本、路径、URL不生成资源事实或执行行为。
- **权限与呈现**：所有派生内容附着当前loaded正文，沿原scope/generation/abort、撤权、过期与请求切换清除；C-only不探测B或资源。主层使用中文阶段、角色和异常原因，正常none不单列；协议／opaque attempt／内容项／原始时间原因码放“引用与摘要”，行ID与原JSON/字节位置放原文引用详情。原始值未改写。
- **数值精度收尾**：总体复核发现JSON数字经Number／JSON.stringify会改写高精度小数及下溢值。仅在现有readJSON增加数字token精确往返条件：非有限值、不安全整数或重新序列化不等于原token时回退原文；不引入数字库，不重写原字节／引用。新增16个真实projectContent回归覆盖1.0000000000000001、0.1234567890123456789、1e-400、负零及格式变化回退，正常整数／小数精确显示，原JSON Pointer及SSE byte_range不变。补正后单一解析文件**61 PASS、0 FAIL/SKIP**，TypeScript noEmit PASS；未重跑无关Go／PG／组件组。日志number-precision-typecheck.log、number-precision-tests.log；上一交付快照保留于number-precision-before，相对上一交付补丁number-precision-increment.patch，新的整体local-increment.patch／delta.json从原开工基线重算。
- **数值补正前Local验证（保留原范围）**：现有M4 Node23.11.0/npm10.9.2、Go1.25.12；测试均使用env -i，不继承凭据，Go GOPROXY/GOSUMDB关闭。最终TypeScript noEmit PASS；contentProjection/content/ContentPanel三文件**86 PASS，0 FAIL/SKIP**；OpenAPI现有校验覆盖85条必需路径。Go db/api纯单测共**7个顶层PASS（含子例42 PASS）**，workbench包编译通过但选择器无匹配测试；相关PG测试已编译、未运行。用例涵盖四观察点与client显式attempt、源字节/摘要/范围/版本不一致拒绝、旧序列化、引用位置、同名ID容器隔离、SSE边界、重复键/原型名/Unicode/预算、到期撤权与惰性原文。类型日志typecheck-final.log，前端frontend-final.log，后端backend-1.log及api-integrity.log，接口openapi-final.log。
- **剩余边界**：PG新增断言（旧reading/rev2元数据隔离、新C-only reading、membership不变、暂停C拒绝）只编译；正式UR→XI正文链、普通用户真实浏览器、锁定Node22.23.1/npm10.9.8、CC02—07全部语义与第二批整体验收仍未关闭。真实session关联、Responses工具往返的充分来源证据、CC13及OpenClaw不由本地结构化展示替代。经验文件无需变化：本轮实现尚未形成新的Target经验。


## 2026-09-21 登录范围启动、运行呈现与首页请求构成：Local完成，真实PG待总体执行

- **范围/基线**：总体批准本轮四项本地补正及 contributions 原入口扩展；唯一实际源仍为 `PRIVATE_HOME/.codex/worktrees/3a2b/X-Insight/output/xi-b-recovery-20260913/source`，HEAD `3552fadffd6e5be72625e99fd890fa6192cea0d3`。开工清单及本轮独立增量均在 `/private/tmp/xi-r8-local-20260921/scope-and-runtime-closeout/`；不覆盖上轮 r8 补丁。本轮未访问ECS、配置PG、读新凭据、启动产品服务、改schema、安装依赖、构建dist、提交/推送或修改UR所有夹具。原DATA-A14/DESK06/CT02完整验收没有被本轮Local结果替代。
- **登录启动**：登录只建立cookie，随后用原 session 接口取得完整当前会话后才挂载业务页；scoped角色缺scope revision时不进入。密码在凭据成功后即清除。覆盖bootstrap session成功/401/不可用/缺revision/撤权，成功后App的同scope会话刷新先于/后于runtime响应，两种顺序都只创建一次费用和运行reading、不取消有效runtime。后续401及scope变化的原失效逻辑保留。登录主层改为用户可理解中文，原OIDC/session技术限制收进展开说明。
- **运行与资源**：测量主层显示操作、可比时延、流式与完成语义；原protocol/kind/version/边界及原始观察字段可展开。毫秒分位与纳秒原始观察不混用，真实零保留，事实unknown仍为“未知”，未识别代码明确提示查原始字段，write_started不升级为完成。资源表增加来源读取权限与分类列，仅使用已有授权投影，分页/冻结/选择/复核依据不变。
- **contributions**：旧 `GetWorkbenchContributions` 默认金额排序不变，委托新的 Ordered 入口；HTTP新增 `order_by=amount|requests`，省略仍amount。两种排序都先执行原reading所有者/TTL/当前授权验证，再聚合原冻结成员及purpose/source快照。请求排序为count DESC＋原维度稳定次序；amount保留旧cursor，requests cursor另绑reading/维度/order，原下钻ref与share.unit=micros不变。DTO补充完整denominator_requests、unassigned_requests、other_known_requests；Top-N守恒，full分页other为0、分母和未归属为reading常量。未新增表、聚合服务或客户端全量重排。
- **首页**：模型、应用、用途/项目可明确按请求数或费用查看；请求比例取完整reading分母，Top5外的其他组和未归属明确列出。旧响应缺计数时显示不可计算，不从Top5推分母。只加载当前选定排序，每个可用维度仍一条Top5请求；切换保留同一reading，取消旧请求并拦截迟到结果。构成指标沿用OverviewContext保存，专题往返保留选择。网关已计/计算参考金额通过原创建reading合同在“应用并读取”后切换，保留真实零，明确参考额非实际结算；费用成员请求数不冒充运行入场/尝试/token，runtime独立、当前待办不受统计期间限制。
- **已执行Local**：现有Node23.11.0/npm10.9.2，`tsc -b --pretty false` PASS；9文件191项定向PASS；观察名称最后补正前 `vitest run` **25文件319项PASS，0FAIL/SKIP，7.46秒**。`node scripts/validate-openapi.mjs` PASS（84 required paths），`git diff --check` PASS。日志：contributions-typecheck-final.log、contributions-ui-final.log、all-frontend-final.log、openapi-final.log。初次前端定向189PASS/1FAIL是旧测试在独立contribution effect完成前读取比例，改为等待原比例断言后通过，没有弱化断言。
- **冻结前观察名称定向补正**：按正式 `internal/sourcefacts/contract/observations/source-observation.schema.json` 的30种 observation_kind 补齐中文名称，保留已有local_delivery_completed显示；local_delivery/financial_result/state_reconciled等以观察/记录表达，不升级为完成、结算或核验成功。未来未识别observation/operation/measurement/state提示“未识别…，见原始字段”；状态unknown仍显示“未知”，原始值仍在可展开字段。仅修改RuntimePage映射、对应测试和本入口，schema/数据分组/依据/API/其他源不变。最新类型检查PASS，RuntimePage **31 PASS，0 FAIL/SKIP，1.68秒**；测试直接遍历正式schema的30种类型，并检查关键语义、未来代码与真实unknown区别、原始字段保留。日志observation-names-typecheck.log、observation-names-tests.log。本次未再跑全组，前述319项是补正前证据；总体后续执行完整覆盖率。补正前交付保留为 `local-increment-before-observation-names.patch`、`delta-before-observation-names.json`；最终累计补丁/清单已更新，另附三文件observation-names-increment.patch便于精确叠加。
- **Go已执行与仅编译**：现有Go1.25.12、GOTOOLCHAIN=local/GOPROXY=off/GOSUMDB=off且显式空XINSIGHT_POSTGRES_DSN，执行 `go test ./internal/api ./internal/db ./internal/workbench -run 'TestWorkbench(Routes|Problem|Contribution)' -count=1 -v`。HTTP三个顶层用例及五个order子例PASS；db三个新增真实PG用例编译成功但全部SKIP（无PG），workbench包编译且no tests to run。日志contributions-go-final.log。没有真实SQL执行、PG计划/P95或Target通过结论；本地scope与排序测试是合成HTTP/DOM证据。
- **交总体真实PG入口**：在总体既有合成PG环境运行 `go test ./internal/db -run '^TestWorkbenchContributionRequestOrder(ConservationAndCursors|FreezesPurposeInterpretation|AuthorizedApplicationProjection)$' -race -count=1 -v`。三例覆盖金额/次数反向排序、六组Top5、unknown/other守恒、零扣费非零参考、稳定分页、旧金额cursor兼容、跨sort/维度/reading拒绝、原ref下钻、迟到成员冻结、项目部分权限、过期/撤权、purpose后续解释冻结以及应用授权source投影。兼容回归沿用 `go test ./internal/db -run '^(TestWorkbenchProjectionReadingAuthorizationPaginationAndLateEvidence|TestPurposeNativeHundredRequestReadingAndRevision|TestSourceFactsHTTPArrivalRevisionReadingAndCurrentPermission)$' -race -count=1 -v`，及现有HTTP正式PG组。查询仍是一次完整分母聚合＋一页分组查询，新增count过滤的实际执行计划/性能待总体PG证据，不提高原性能阈值。
- **交付边界**：本轮最小补丁local-increment.patch、路径before/after与外部变动delta.json、最终清单after.json均在上述子目录。`internal/api/workbench_browser_postgres_test.go`相对开工清单另有外部变化，未由本任务写入且不纳入补丁；已保留事实边界。锁定Node22.23.1/npm10.9.8、真实PG/浏览器和统一候选仍由总体执行。

---

## 2026-09-21 P1部分权限与原规划呈现补正：Local完成，新候选及浏览器仍待总体验收

- **授权与身份**：总体明确批准本地最小403修复、六组件文案/技术层次、案件单一专题和ResourcesPanel清单＋属性栏；唯一实际源仍为 `PRIVATE_HOME/.codex/worktrees/3a2b/X-Insight/output/xi-b-recovery-20260913/source`，HEAD `3552fadffd6e5be72625e99fd890fa6192cea0d3`，保留其已有WIP。r7/P3 r3已退出及后续统一构建由总体负责；本轮未访问ECS、改变权限/凭据、启动服务、部署、推送或创建正式候选。目录名 `xi-r8-local-20260921` 仅标识本地增量，不代表r8已构建或通过Target。
- **403前后**：原费用阅读403触发全局scope-changed，App卸载总览→session 200→重挂→再次403。现仅精确 `POST /api/v1/workbench/readings`、`403/workbench_scope_denied` 且响应scope revision等于当前revision沿用既有局部资格拒绝；费用区显示无权，获准runtime/queue可保留。缺失/变化revision、其他拒绝码、401、reading GET/子路径保持原失效行为。未改App的全局授权失效逻辑。r3请求记录没有该次403响应体/版本头，本地合成HTTP通过不冒充该头部已Target实测。
- **主层与引用前后**：ExecutionDetailPage、DetailViewTabs、InvestigationView、status、ReviewStart、ReviewBasisView改为中文任务语义；原story/graph/chronology/proof路由值不变。主层保留结果、局限、引用关系和可区分的短引用/修订号；完整执行身份、节点/完整性代码、原始限制声明、资源/内容/证据哈希可展开。未知原因码与关系明确待确认，不猜测；模型名和来源原文保留。引用选择、关系值、精确阅读截止、证据/因果计算及命令序列化不变。
- **导航前后**：案件从费用进入原先费用/安全同时active且面包屑缺案件层。现合法且有权的来源只保留一个当前专题，面包屑包含“案件详情”；直接案件及无效/无权origin落安全与复核，原origin验证未放宽。9项来源矩阵覆盖费用、使用、运行、执行、复核、总览、直接进入及无权/外部来源。
- **资源前后**：原每条资源全部属性平铺，现为可比较清单（资源名/版本、位置、操作/来源结果、输入关联、后续修订/撤回/前驱提醒）＋所选属性/依据/ReviewStart。宽屏两栏，1199及以下属性排在清单后；表格仅容器内滚动。原资源字段与复核块逐字保留，原API、分页、目标身份验证、授权、合成标记和冻结reading不变。选择键用JSON数组完整绑定reporter四元范围＋record_ref；阅读ID/membership/request切换重建面板，失效清空后不留旧选中内容；所选记录的修订/hash变化亦重建复核编辑器。
- **Local验证**：M4已有Node `v23.11.0` / npm `10.9.2`。最后精确补正前项目实际 `tsc -b --pretty false` PASS；`vitest run` **25文件／301测试PASS，0 FAIL/SKIP，7.53秒**。日志 `/private/tmp/xi-r8-local-20260921/final-typecheck.log`、`final-all-tests.log`。403先行2文件50项通过；资源3文件30项通过。新用例覆盖真实request层＋App局部无权/撤权清旧、精确拒绝矩阵、完整引用展开与未知代码、单一专题、同record_ref不同reporter资源选择、reading切换立即清旧和不继承选择。原资源复核用例已走清单选择，仍断言精确资源修订/原执行截止/两份reading。最终 `git diff --check` PASS。未构建dist；锁定Node22.23.1/npm10.9.8、CI、Artifact、Target/browser均未由本轮验证。
- **总体最后精确审阅补正**：修正本轮误将中文severity标签写入CSS类的回归，className恢复原机器severity值、中文仅作可见文本；新增warning/error两例同时核对类名和文案。三处父节点提示改为中文，原关系判断不变；redacted显示“脱敏采集模式”，connector_checkpoint_is_current显示“当前已知导入检查点为最新状态”，不升级为内容效果已核验或全来源覆盖。最新 `tsc -b --pretty false` PASS、App定向 **53 PASS／0 FAIL/SKIP，3.51秒**（`precision-typecheck.log`、`precision-app-tests.log`）；未重跑无关后端或全组，不将此前301项记为此次再跑。前一版补丁/清单保留为 `local-increment-before-precision.patch`、`delta-before-precision.json`；当前 `local-increment.patch`／`delta.json` 已更新为最后精确补正版，仍仅Local，待总体统一冻结/构建/浏览器验收。
- **失败记录**：403新测试首次失败来自撤销后mock又返回旧session，改为持续返回撤销态后通过；文案调整后的旧选择器按新标签更新，未删弱行为断言。一个既有App断言只等标题就检查effect请求，出现一次时序失败；改为等待同一请求事实并保留不得探测posture的断言，最终全组通过。
- **增量交付**：开工源码hash在 `/private/tmp/xi-r8-local-20260921/before.json`，最终本任务before/after、保护路径和外部变动见同目录 `delta.json`；最小补丁 `local-increment.patch` 仅包含本任务10个实现/样式、10个测试及本入口，建立在开工WIP字节上而非HEAD。开工后检测到 `internal/api/workbench_browser_postgres_test.go` 哈希变化；本任务没有写入该文件，补丁不包含，不将其归为本轮实现或已保护未变。

| 原标准 | 本轮Local对应 | 仍待验收 |
| --- | --- | --- |
| 31共享详情/原专题与返回；32 DESK-02/05 | 只选一个合法来源专题、案件面包屑补层；原阅读/引用/返回回归保留 | 正式账户费用→执行→资源→复核→案件→返回/刷新，以及失效与撤权 |
| 33 UI-A02；57 §5.1主层职责 | 中文任务术语，类名/机器码/完整ID/哈希和原始声明下钻；未知不推断 | 新资产下执行详情、复核表单和案件的实际可读性 |
| 33 §2资源清单＋属性侧栏；UI-A01；32 DESK-01/03 | 清单比较与所选属性，完整reporter身份，阅读切换清旧；响应式源码已落地 | 1440/1920并排、1024/736/360/320重排、长名称/展开后无整页横溢、局部表滚动和实际选择/复核 |

本轮只完成上述已批准的Local补正。原规划P1/UI-A整体仍有待验收项，不能称页面已全面符合规划、浏览器已通过或生产能力已完成。

---

## 2026-09-21 P1首批界面收口：三项已确认缺陷已做Local最小修正；新界面浏览器待验

- **总体独立审阅后的状态补正（当前最终版本）**：确认`InvestigationCase.status`正式合同为open/sealed/archived，本轮原“open以外均已封存”文案确有回归。已仅在ProductPages显式映射“进行中／已封存／已归档”，未知值显示“状态待确认”；原始status在“案件状态代码”details内保留。App复用现有caseDetail夹具新增三合法状态及未知状态4组断言，核对准确文案、原始码可展开、非sealed不显示已封存，未改协议/权限/动作规则。补正后`tsc --noEmit`及**App单文件50项PASS、0 FAIL/SKIP、3.47秒**；日志`/private/tmp/xi-p1-status-typecheck-20260921.log`、`/private/tmp/xi-p1-status-app-20260921.log`。按总体要求只重跑受影响App测试，没有重跑后端或全部前端。此次只续改原范围内的ProductPages/App.test及本入口，其余文件哈希未变，源码现冻结供独立验收。
- **远端边界**：总体回传ECS P3 r6候选/r2运行主链PASS：普通scoped.reviewer总览→费用计算参考值¥0.000700（charged=0）→同一执行→资源→复核→跟进→重开→返回/刷新原reading、期间/project-2保持，双cutoff独立、case版本2→3一次；过期提示、撤权拒绝以及进程退出验证通过。此条是总体执行回报，本任务未重跑或独立读回完整远端日志。远端窗口已关闭、合成cluster停止；ECS候选仍为r6，不能把本轮Local UI修改称为已部署。
- **已实看输入**：`PRIVATE_HOME/Desktop/projects/PRIVATE_PERSONAL_ARCHIVE/output/playwright/ur-xi-p3-20260921/`下`overview-1440.png`、`case-ready-1440.png`、`case-ready-1920.png`、`case-ready-360.png`、`cost-expired-1440.png`。仅以case-ready系列判断完成加载的案件页面，未把case-1440加载截图当结果。对照PRIVATE_PERSONAL_ARCHIVE原31/32/33报告中的桌面/连续性与33 UI-A02“技术细节不挤占主要判断”，以及当前代码确认了下列问题。
- **总览**：原header下select继承全宽、与标题争抢空间，导致“已知请求趋势”“用途与项目”碎行。局部overview样式让标题不被压缩、控件使用有界宽度且空间不足时整项换行；无缩字体或重设计。队列范围、runtime/来源采集缺口以中文解释已知状态，未知限制明确保留未知；原机器码在原生details中按需查看，不删除或改写返回值、分母和独立reading语义。
- **案件主层**：Case/Findings/Hypothesis/Scope/Executions/Citations/Annotations与Evidence Pack边界提示改为调查案件、调查发现、待验证假设、关联执行、证据与缺口等中文。原始提示词、模型回复、访问凭据不可粘贴的限制完整保留；有证据支持/按规则推导/假设/未知分类仍区别。发现ID/分类代码、记录人ID、案件发现引用移入details；关联执行按钮仍用原精确execution/as_of导航，完整ID可展开；复核依据与历史显示中文版本名称。证据supports/contradicts/context及缺口limits/blocks/context仍分别表达，不合并语义，原代码/校验值保留。
- **费用失效态**：期间卡片沿用现有reading/busy/error判断：实际读取中才显示“正在读取”，无reading且已失败时显示“阅读已失效或未能完成，待重新读取”；来源期间副文案相应等待，避免暗示自动新建。原显式重新读取按钮与所有请求/状态/权限逻辑不变，没有新增状态系统。
- **Local验证**：M4已有Node23.11.0/npm10.9.2；`tsc --noEmit` PASS（日志`/private/tmp/xi-p1-ui-typecheck-final-20260921.log`）；状态补正前的6个受影响测试文件**125 PASS、0 FAIL/SKIP、4.43秒**（该版本清单保留在`/private/tmp/xi-p1-ui-delta-before-status-20260921.json`；不把此125项结果记作补正后全组六文件重跑。OverviewPage/App/FindingLifecycle/ReviewExecutionContext/WorkbenchNavigation/WorkbenchPage，日志`/private/tmp/xi-p1-ui-focused-final-20260921.log`）。新增总览中文解释/未知码折叠后仍可查看测试；既有案件用例补分类与敏感内容提示、既有403/409/410导航用例补静止待重读断言。仅更新原UI文案选择器，原请求/权限/保存行为断言不删不弱化。新增测试曾因循环重复打开同一details而自相矛盾，修正测试为先逐项核闭合再单次打开，最终通过。`git diff --check` PASS。
- **精确范围**：6个前端实现/样式文件＋3个测试＋本入口；开工69个“已有候选＋本次目标”路径中另59个哈希未变。后端/协议/schema/权限、UR拥有的browser fixture、既有ExecutionRuntimePanel测试与其它WIP不动；未构建dist、未启任何服务/访问ECS/开subagent/发送跨任务消息。前后清单`/private/tmp/xi-p1-ui-before-20260921.json`和`/private/tmp/xi-p1-ui-delta-20260921.json`。
- **剩余明确缺口**：本轮读取的是修改前真实截图，未产出修改后截图；jsdom/类型检查不证明像素布局、五宽度表现或正式账户浏览器交互。需后续获准窗口用本轮精确资产验证总览标题/状态展开、案件中文及引用展开、费用过期静止态；尤其overview/execution 1920与总体指出的部分权限/修订组合仍未浏览器验。原r6费用/case五宽度无横向溢出不能推广到本轮新源码或全部UI-A；亦未在锁定Node22.23.1/npm10.9.8或CI重复本轮验证。P1原31/32/33及UI-A整体未关闭。

### 本轮前端SHA-256

- `frontend/src/App.test.tsx` — `f39798d71c207fa48cb124d1741c7777dbb729ccadd1bb0b0083d5c74465f847`
- `frontend/src/FindingLifecycle.tsx` — `92f2d80176467dfb3672e25bcd16e3b6111b987b8a4d845eb3b0780eecb9a783`
- `frontend/src/OverviewPage.test.tsx` — `8e4b6c03a70dc3c7a657b04abfbf74341313443feb2491b62587e721ef8a1656`
- `frontend/src/OverviewPage.tsx` — `c1efae753ab3e2e462a6103279d07d9e33386019df6ab33eda1d042d71e62e28`
- `frontend/src/ProductPages.tsx` — `b46654ba2efb5767a188171b2bc421e22782b69b5381334534837e948f6984f1`
- `frontend/src/ReviewBasisView.tsx` — `c3b59cd5c2e068fff77404f37f2c3afbb5b582628917688a749562d12c5fc50f`
- `frontend/src/WorkbenchNavigation.test.tsx` — `b161cb549209f9d0385d5f08ee31c2454429a879f3bf437e11affdd2e53b7e06`
- `frontend/src/WorkbenchPage.tsx` — `f40de439d5c7b0069a5da1792ee809aad97f20b3c4d06ce4558af76873628751`
- `frontend/src/overview.css` — `74f2fb48771d2c34f0ecd85305309b7344bf13b511a6979ffa92468b1087cd26`

---

## 2026-09-21 r5当前结论：真实PG／正式HTTP回归已通过；浏览器仍待验

- 本任务已读回总体提供的`PRIVATE_HOME/Desktop/test/ur-xi-migration-20260920/evidence/ecs-product-p3-r5-progress-20260921-c.json`，以下为该快照的真实ECS隔离验证结果；远端执行由总体完成，本任务仅同步文档。下方r4及更早“待复跑/仅编译”的条目保留为历史过程，当前PG/HTTP状态以本节为准。
- **唯一正向完整PASS**：`TestReviewExecutionContextAtomicDurableReplayAndRestore`，11.87秒，1顶层通过；含preview/create、持久执行与资源关系、过期读取拒绝、获批测试reading absence注入、原receipt replay、重评/进度、封存/Restore、精确reporter撤权拒绝及撤权后历史Restore。
- **相关DB回归PASS**：13顶层、48项（含子项），111.32秒；包含首次失败零写、resource-only、锁竞争后到期、费用reading精度、资源身份/冻结/撤权、运行reading独立权限及历史恢复等所选回归。
- **正式HTTP／native角色回归PASS**：8顶层、11项（含子项），52.03秒；包含POST/GET精度、非法或未授权输入零写、正式账户/CSRF/角色、撤权、费用分页及native备份恢复与只读检查。上述三组均exit0、0 FAIL、0 SKIP，命令均带`-race -count=1`；这是所选真实PG/HTTP回归通过，不表示全仓测试或浏览器整链通过。
- **构建与剩余边界**：同快照`xi-build-importer` exit0、5.35秒；stage为`xi-build-harness/status=running`，其余harness构建尚无完成证据。总体确认浏览器尚未开始；费用→执行→资源复核→案件→返回的真实浏览器链与P3整体仍待验，不能据此宣称部署/Production或整体交付完成。
- 本轮仅更新本入口；源码/测试保持r4交付现状（撤权测试SHA `d47896dbf13d05a57f35ebeb628e1b990a658020faca510634a2618b929bc73f`）。未新增测试、构建、远端操作或跨任务消息；总体继续独占远端P3窗口。

---

## 2026-09-21 r4撤权夹具修复：精确停用resource-only reporter grant，待总体复跑

- 已读总体指定`PRIVATE_HOME/Desktop/test/ur-xi-migration-20260920/evidence/ecs-product-p3-r4-progress-20260921-a.json`：唯一正向已越过absence注入、receipt replay、持久重评/进度、Seal及第一次Restore；最后撤权夹具原297行因`workbench_access_grants_has_capability_check`（23514）失败，整个命令10.23秒、无SKIP、UR/XI源码未漂移。这仍不是全正向通过，撤权后拒绝/历史Restore待验。
- 核对当前migration39:20–23：grant必须保留至少一种capability，active=false不使该check失效。独立reporter行只有allow_resource，清空它会让数据不合法。正式`workbench_grant_control.go` revoke分支使用active=false；runtime/resource及loadWorkbenchAuthorization均只认可active授权。故停用该精确grant是现有撤权合同，不需要修改check或赋无关capability。
- **唯一测试文件两处最小修复**：`TestReviewExecutionContextAtomicDurableReplayAndRestore`最终撤权和`TestReviewExecutionContextFailuresLeaveNoPartialRows/grant_changed`，都改为SET active=false，WHERE严格绑定fixture subject、record.Reporter.SourceSystemID、`project-`＋Reporter.ProjectID及cost_project_ref IS NULL（与原INSERT一致）。保留所有capability值，原UR target的费用/runtime grant不受影响。原失败/零写/历史restore断言全部保留。
- 已审计本任务`internal/api/review_execution_context_postgres_test.go`，没有直接修改grant或allow_resource=false的同类错误，无需改API夹具。UR所有的browser harness未改。
- **Local**：已有Go1.25.12，GOTOOLCHAIN=local/GOPROXY=off/GOSUMDB=off并显式空PG变量，`go test ./internal/db ./internal/api -run '^$' -count=1`离线编译通过（db1.255秒、api1.973秒，均no tests to run）；日志`/private/tmp/xi-context-r4-revoke-compile-20260921.log`。`git diff --check` PASS；没有运行真实PG/远端，没有改产品/schema/权限合同或生成资产。
- 测试源码SHA：`3f0598d7ddb607e9e19549025321d1ccaa5d7e01d32813691155bd3fd716fbed` → `d47896dbf13d05a57f35ebeb628e1b990a658020faca510634a2618b929bc73f`。63个开工路径只改该测试与本入口，另61个哈希不变。前/后清单`/private/tmp/xi-context-r4-revoke-before-20260921.json`、`/private/tmp/xi-context-r4-revoke-delta-20260921.json`。
- 交总体先沿既定唯一正向selector复跑，通过后再检查grant_changed及全组。本任务源码保持稳定；按要求不跨任务send，由总体读取final与本入口。

---

## 2026-09-21 r3修复交付：获批隔离测试故障注入已实现；待总体唯一正向复跑

- 总体已独立读回migration29/31并明确放行本夹具的一次精确例外：仅newSourceFixture/workspaceTestDSN工厂拥有的临时数据库、单事务内暂时禁用4个特定immutable触发器，按准确reading删除，恢复ENABLE ALWAYS并验证后提交。此授权更新仅解除下节阻塞涉及的测试故障注入；不是生产清理功能，也不变更migration/生产权限/运行规则。
- **唯一测试修改**：`internal/db/review_execution_context_postgres_test.go`新增该正向专用`injectExecutionReviewReadingAbsence`。从工厂返回的实际DSN解析数据库名（不打印DSN/凭据），要求`migration_test_`＋32位hex、不同于base DSN数据库；事务内`current_database()`必须精确匹配工厂名且不等于base。任一前置失败都在DDL/DELETE前停止。
- 整个例外在同一事务、defer Rollback保护内：对精确4表/4触发器先核存在且状态A，再暂时禁用；DELETE source/purpose成员及manifest均以`reading_id=cost.ID`限定；父表DELETE同时绑定准确ID与fixture owner，各须RowsAffected=1；runtime按准确runtime.ID删除。恢复四触发器ENABLE ALWAYS后逐一查询pg_trigger确认A，才允许Commit。只操作该测试临时reading及其成员，不删除source文档、purpose修订或持久case/receipt。
- 正向先通过现有`GetWorkbenchReading`/`GetRuntimeReading`入口、传各自准确ExpiresAt，断言ErrExpired；这只是推进读取入口的注入时钟，不修改冻结时间。故障注入提交后查询两父reading均不存在；与注入前的持久case/finding/links/assessment/actions/labels/creation receipt全行快照比较不变。原精确receipt replay、请求hash冲突、重评、not_started→in_progress、seal、历史restore、撤权拒绝及撤权后历史restore断言全部保留。
- **Local**：已有Go1.25.12、GOTOOLCHAIN=local/GOPROXY=off/GOSUMDB=off，显式空PG变量执行`go test ./internal/db -run '^$' -count=1`退出0，1.347秒、`[no tests to run]`；这是离线编译，不是数据库通过。日志`/private/tmp/xi-context-r3-injection-compile-20260921.log`。`git diff --check`通过，未安装/联网/运行数据库或访问远端。
- 源码SHA-256：`328a5593f4adfe08883fd7bef11f1b4c508e88c2c0cf5c27028ac8607a392e1d` → `3f0598d7ddb607e9e19549025321d1ccaa5d7e01d32813691155bd3fd716fbed`。开工63路径仅本测试与本入口变化，另61个原候选哈希保持不变；前/后清单`/private/tmp/xi-context-r3-injection-before-20260921.json`、`/private/tmp/xi-context-r3-injection-delta-20260921.json`。无其它源码、UR browser harness、schema、权限或产物修改。
- 下一步仍由总体独占远端，先重跑`go test ./internal/db -run '^TestReviewExecutionContextAtomicDurableReplayAndRestore$' -count=1 -v`（总体可沿用其race/json参数）；通过后再按既定计划扩展。按指示不跨任务发送结果，由总体读取当前final/入口/delta。源码现保持稳定。

---

## 2026-09-21 r3诊断：正向已越过preview/create；清理夹具受不可变触发器阻塞，未擅自绕过

- 已读总体指定`PRIVATE_HOME/Desktop/test/ur-xi-migration-20260920/evidence/ecs-product-p3-r3-progress-20260921-a.json`：唯一正向`TestReviewExecutionContextAtomicDurableReplayAndRestore`在18.44秒以`workbench_source_members_reading_id_fkey`（23503）失败于原测试156行DELETE费用reading。此前preview/create及Case执行/资源关系断言已越过；这只是该正向的前段证据，全测试未通过、无SKIP、未跑全组，不能宣称持久重评/restore已通过。记录中UR/XI source_changes均为空。
- **更深的准确阻塞**：成本reading的四个子表`workbench_source_members`、`workbench_source_manifests`（migration29:55–90）、`workbench_purpose_members`、`workbench_purpose_manifests`（migration31:40–58、104–109）均以ON DELETE RESTRICT引用父reading，且四个同名`<table>_immutable`触发器为BEFORE DELETE/FOR EACH STATEMENT/ENABLE ALWAYS，调用无条件RAISE的`reject_source_fact_mutation`（migration29:76–80）。因此“先子项再父项”仍会失败，甚至对子表0行DELETE也会触发拒绝。不能仅补四条DELETE就交下一轮PG。
- 已搜索现有db/hostctl/cmd/migrations及相关文档，未找到受支持的source/purpose reading清理入口，也未见后续migration移除上述触发器。原A0性能测试仅直接删父reading，不能作为本带source/purpose reading的有效入口。既有source/purpose负向恢复测试会显式暂时DISABLE特定immutable触发器以构造损坏；那是测试故障注入，不是生产清理入口。
- **边界判断**：总体本次明确“不得改schema/cascade/产品访问规则”，所以本任务不自行添加触发器禁用、改session_replication_role、改FK、换reading身份、伪造receipt或用仅过期替代“两份临时reading已删除”的原验收。未改产品或测试，未执行数据库/远端命令；此次没有待运行的新代码，避免无收益重编译/复跑。
- **正向后续静态核对**：CreateReview先正常请求hash及当前case权限校验后返回已有receipt，不再读取live reading；改变同operation上下文仍应hash冲突。resolveFindingBasis从creation receipt＋case_executions＋原resource links取context，线上仍检查当前执行/资源权限，不查临时reading。初始start_review已生成not_started进度，后续record_review不改变进度，接着in_progress是合法迁移；每次读取最新CaseVersion/Assessment.Version且所有动作发生在seal前。SealCase使用持久case/assessment快照，ValidateFindingAssessmentRestore沿精确持久引用检查、online=false不依赖当前grant；撤销reporter allow_resource后CreateReview仍先做当前权限检查。未发现另一处明确夹具前置错误；这些是静态结果，不能代替真实PG后半段验证。
- **交总体的最小具体决定**：若保留“两份reading物理删除后仍可重评恢复”的原验收，需要明确允许仅在本测试工厂拥有的隔离数据库内进行一次受限故障注入：一个事务中仅对上述4个精确immutable触发器暂时禁用，DELETE严格绑定本夹具cost.ID的4个子表行，再删除准确cost.ID及runtime.ID；恢复4触发器ENABLE ALWAYS并核对后提交（失败全部回滚），清理后核父reading不存在且持久case/receipt快照未变。此例外不修改migration/生产代码/运行角色或目标数据库。若不允许，保留当前现场和原断言，需总体另定可支持的验收方式；本任务不擅自缩水。
- 本轮仅本入口文档修改，所有源码/测试及上轮3个修复SHA不变。当前前后清单`/private/tmp/xi-context-r3-before-20260921.json`和`/private/tmp/xi-context-r3-delta-20260921.json`。按总体指示不再跨任务send，由总体读取本任务final及这些文件。

---

## 2026-09-21 r2增量：费用reading创建精度修正已获批并完成Local；待单一正向PG复跑

- 总体提供的`PRIVATE_HOME/Desktop/test/ur-xi-migration-20260920/evidence/ecs-product-p3-r2-progress-20260921-a.json`显示资源登记错误已消失，20项新夹具初始化改在`context preview workspace input is invalid`失败；总体报告50.67秒、0 SKIP。远端日志未打印实际纳秒余数，不能声称从该日志直接确认了具体数值。
- **已证实的产品冲突**：费用`CreateWorkbenchReading`原样返回纳秒级cutoff，而pgx v5.10.0的实际timestamptz二进制编码会截断至微秒，GET读回数据库值；严格`NormalizeExecutionContext`拒绝非微秒的execution_as_of，且preview在进入业务事务前调用它。共享真实fixture命令构造器的离线测试经实际pgx编码/解码复现“原纳秒值被拒、数据库精度值合法”，同一命令移除context后合法，定位精度校验而非其它资源字段。真实fixture不截断返回值掩盖问题；新增preflight失败信息包含具体context错误、初始cutoff、submicro余数及数据库cutoff。
- **总体已独立审阅并明确批准**：只在费用reading创建路径、Resolve之后、BeginTx之前，将now及期间两端转UTC并截断至微秒；期间塌缩返回ErrInvalid。与已存在的runtime创建行为一致，无通用新层、无读取接口修改、无严格输入放宽。首次返回和SQL冻结值共用相同时间，ExpiresAt仍为cutoff＋原TTL。
- **兼容边界**：已有持久reading时间本就是微秒，无迁移/回填；旧成员hash、receipt、读取合同不改。旧客户端保留的纳秒初始响应/URL不能默默改写成新命令；需读取正式GET值并重新预览。原严格context校验继续拒绝纳秒输入。
- **回归代码**：`TestReviewExecutionContextCostReadingPrecision`以确定有纳秒尾数的创建时钟，检查相对/绝对期间、cutoff/expiry/两端创建与GET读回一致、原TTL、冻结身份及严格context合法；500ns区间原Resolve合法，微秒截断塌缩后ErrInvalid且reading全行快照不变。`TestReviewExecutionContextCostReadingHTTPPrecision`使用现有正式TLS/session/CSRF/native角色工厂，检查真实POST/GET同一合同、Asia/Shanghai展示区间及塌缩HTTP400零reading写入；未改UR所有的browser harness。
- **Local验证**：Go1.25.12已有工具链、GOTOOLCHAIN=local/GOPROXY=off/GOSUMDB=off，显式清空PG相关变量。定向`TestReadingRequest.*`2顶层、`TestExecutionContext.*`4顶层、共享fixture精度诊断1顶层，共7顶层PASS、0 FAIL/SKIP；db/api完整包编译通过，api本选择器为`[no tests to run]`。日志`/private/tmp/xi-context-r2-local-20260921.log`；`git diff --check` PASS。新增真实PG/HTTP测试仅编译，未在M4运行或连接数据库。
- 相对r2开工63文件快照，仅以下3份源码/测试及本入口更新，其余59个原候选哈希不变；精确前后清单`/private/tmp/xi-context-r2-before-20260921.json`、`/private/tmp/xi-context-r2-delta-20260921.json`。唯一source/HEAD及授权边界沿用下文；无schema、GRANT、前端、dist、依赖、凭据或远端动作。

### 本增量精确SHA-256

- `internal/db/workbench_store.go`：`d4a10a21f8207824673c1fa589814c34ac28dd7a3b2d07283e2ea286eb00f63b` → `cab36a147f6ff95e6e76d1ce8821cd5643009c3e0f186a912e4dfa09140681c1`。
- `internal/db/review_execution_context_postgres_test.go`：`de0150e293ec3341664a3c364cad84214f48865fece9fc09b973436eac5a922c` → `328a5593f4adfe08883fd7bef11f1b4c508e88c2c0cf5c27028ac8607a392e1d`。
- `internal/api/review_execution_context_postgres_test.go`：`cce3b974bbf2da727fe3c33ffbd6dbca77f96a524cfb5bb9244fa8b56542a450` → `b8a4327482a861451dff1db1a323b5fe5c9c4ff03175760f83efebb45a3f7a9c`。

### 交总体的下一验证

1. 先只跑`go test ./internal/db -run '^TestReviewExecutionContextAtomicDurableReplayAndRestore$' -count=1 -v`，确认共享fixture的preview/create真实合法，再恢复全组；本次Local不能替代该正向通过。
2. 通过后纳入`go test ./internal/db -run '^TestReviewExecutionContextCostReadingPrecision$' -count=1 -v`及`go test ./internal/api -run '^TestReviewExecutionContextCostReadingHTTPPrecision$' -count=1 -v`（各1顶层/3子项），再按总体计划运行原负向与期限锁竞争回归。
3. ECS同步与唯一远端窗口由总体管理；本任务交付后保持源码稳定，不自行扩大验证环境或运行真实流量。

---

## 2026-09-21 当前增量：ECS发现的资源reporter夹具错误已最小修复；待总体复跑

- 已读取总体提供的`PRIVATE_HOME/Desktop/test/ur-xi-migration-20260920/evidence/ecs-product-p3-xi-db-failures-20260921.json`。文件21项中20项为本轮新测试在共享初始化的`resource registration`失败，另1项为既有native restore成功日志，不能计为失败。总体报告相关旧资源/runtime/restore回归18 PASS/0 SKIP；本任务未操作ECS。
- **根因仅在新夹具**：`newExecutionReviewFixture`将`resourceForRuntime`默认的reporter/target都保留为既有UniRouter `f.source`。正式`RegisterSourceOfflineAuthorization → ensureResourceReporter → validateResourceIdentities`要求reporter的`source_key=synthetic-resource:<UUID>`、`source_type=ResourceOfflineSourceType`、`deployment_ref=SourceInstance`且active；既有UniRouter身份不符合。`ON CONFLICT(id) DO NOTHING`不会把旧source改写为reporter，故正确拒绝ErrScopeChanged。参照已有通过的`TestResourceReviewFullChainAndHistoricalRestore`独立reporter做法修复。
- **唯一源码改动**：`internal/db/review_execution_context_postgres_test.go`。生成独立reporter UUID，仅改`record.Reporter.SourceSystemID`，原Target/执行事实不变；走原正式登记helper建立reporter后，在隔离测试夹具中为该reporter及其精确project插入`allow_resource`测试grant。UniRouter原grant仅开启`allow_source_runtime`，不再将资源读取权误给target来源。晚到revision沿用同一reporter；现有撤权、零写、锁等待及所有断言保留。**没有修改生产逻辑/合同/权限/schema/GRANT规则、导入helper或UR浏览器harness。**
- 源码SHA-256：修改前`db62aec2cf1bf8cb574c6d2d06966baa33804df2a4b1374d8fd1364f40ea1faf` → 修改后`de0150e293ec3341664a3c364cad84214f48865fece9fc09b973436eac5a922c`。下方9月20日24文件清单为上一版交付快照，仅这一测试文件由本增量替代；不覆盖原清单。
- Local离线编译PASS：已有Go1.25.12，`GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off XINSIGHT_POSTGRES_DSN= XINSIGHT_LOCAL_TEST_DATABASE_SCOPE= .../bin/go test ./internal/db -run '^$'`，退出0，`2.382s [no tests to run]`。日志`/private/tmp/xi-context-fixture-compile-20260921.log`；`git diff --check` PASS。未执行PG用例、未访问数据库/远端，不把编译通过写成根因修复的Target实证。
- 本轮开工63个已有改动/未跟踪文件哈希中，除上述夹具与本入口文档，其余61个哈希保持不变。前/后清单`/private/tmp/xi-context-fixture-before-20260921.json`、`/private/tmp/xi-context-fixture-delta-20260921.json`。其它P3候选保持稳定。
- 下一步由总体独占ECS同步此单文件并复跑原`^TestReviewExecutionContext(AtomicDurableReplayAndRestore|FailuresLeaveNoPartialRows|ResourceOnlyRemainsLegal|ExpiresDuringLockWait)$`选择器；后续PG/API/frontend/build仍按总体当前计划执行，本任务不扩张远端授权。

---

## 2026-09-20 当前交付：execution_context v2 Local实现与离线检查完成，真实PG/Target待验

- 总体已明确审阅放行并要求实施。唯一事实源仍为`PRIVATE_HOME/.codex/worktrees/3a2b/X-Insight/output/xi-b-recovery-20260913/source`，HEAD `3552fadffd6e5be72625e99fd890fa6192cea0d3`；未提交/推送。当前任务`01a0bf2a-0897-7ec2-857c-4cc617935501`，总体`01a0a68e-5141-7482-a9b1-d426cb53fec7`。cwd只作项目关联。未开sub-agent、未联系旧主管、未碰其它任务。
- 已在现有费用→执行→用户选中资源→开始复核加入可选`execution_context`；资源-only继续合法，不自动选入Evidence/Gap。Case执行关系使用原费用reading.cutoff；运行/资源reading保留独立cutoff。前端预览显示服务器resolved值，沿用现有时间格式及可展开短ID；未返回匹配上下文时禁止确认，不静默丢掉关联。
- 首次preview/create在原scope及同一业务tx内核owner、当前grant、TTL、费用冻结成员、唯一execution/request映射、evidence锚的实际event_hash，以及资源完整reporter/target/request/ref/revision/hash和runtime冻结成员。重用原费用/运行reading校验，仅抽出可接收tx的query helper，无新连接、无AddCaseExecution。
- `case_executions`与finding/resource/action/label/receipt在同一事务内写入，Case只推进一次版本。总体指出的label竞争窗口已修正：`commitWorkspaceTx`可选beforeCommit回调在`refreshScopedCases`所有等待之后、现有`a.CommitCheck`包住的最终提交回调内，用DB `clock_timestamp()`复核两份期限。旧调用保持原行为；caller传入的now不能延长reading寿命。
- 规范上下文进入basis digest与既有request hash/receipt。后续重评从creation receipt＋精确case_executions＋不可变resource links恢复，继续检查当前权限，不要求短寿命reading仍存活。receipt replay继续先核当前case权限和正常请求hash，不回填、不重验已消费的reading。历史restore和pack校验检查执行关系及各动作上下文一致性，不读取reading、不依赖历史actor现在的grant；HTML导出也表达两个截止。
- **兼容边界**：未带context的旧v1/v2/v3 basis、真实所选引用的命令/回执嵌套字节、digest和hash输入保持一致（独立旧结构布局单测）；没有放宽旧校验。新版写入的context-bearing记录/pack不保证旧二进制可读，严格unknown-field旧读者会拒绝，旧读者不能被宣称兼容本扩展。未改schema、migration、GRANT、表定义、原7文件候选/历史身份补正、dist、依赖或凭据。

### 本地证据

- Go：直接使用**已有缓存Go1.25.12**，`GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`，未下载/安装。初次自动toolchain校验失败、随后沙箱缓存写失败均为环境失败；切到该已有二进制及获准缓存访问后通过。最终纯`internal/workspace` **24个顶层测试PASS，0 fail/skip**，含新增4个ExecutionContext测试；日志`/private/tmp/xi-context-workspace-final-20260920.jsonl`。
- 受影响db离线单测**7个顶层测试PASS**（内容assembly/queue/scope、真实Store路径的receipt重试21个子场景、runtime内容旧字节与解释版本）。日志`/private/tmp/xi-context-go-local-20260920.log`。这些使用离线测试驱动，不冒充PG约束或并发验证；api包该选择器无匹配测试，仅编译。
- 新PG/HTTP测试与db/api全包 **`go test ./internal/db ./internal/api -run '^$'` 编译PASS**，明确0数据库测试运行；最终命令显式清空`XINSIGHT_POSTGRES_DSN`及`XINSIGHT_LOCAL_TEST_DATABASE_SCOPE`。未读取、连接或使用PG凭据。
- M4仍为Node23.11.0/npm10.9.2，未更换工具。`tsc --noEmit` PASS；`frontend/scripts/validate-openapi.mjs` PASS（84 required paths）。最终前端 **25文件、272测试PASS，0 fail/skip，8.64秒**；覆盖Statements81.19%/Branches72.29%/Functions76.61%/Lines83.66%，达到项目门槛。日志`/private/tmp/xi-context-full-final-20260920.log`，报告`/private/tmp/xi-context-coverage-final-20260920/coverage-summary.json`。
- 新前端8项覆盖选择资源才附context、显式resource-only、缺失/不匹配/过期preview拒绝、精确pending重试、后续basis双截止；既有本任务`ExecutionReadingInheritance.test.tsx`增加1项真实面板→资源复核调用传参测试（该文件共10项）。原用户WIP `ExecutionRuntimePanel.test.tsx`未改。组件测试不是浏览器/同版服务验证。
- 相对本阶段开工41路径哈希基线，仅`XI-CURRENT.md`和此前本任务的`ExecutionDetailPage.tsx`、`ExecutionRuntimePanel.tsx`、`ExecutionReadingInheritance.test.tsx`发生续改，其余37路径逐文件哈希不变。`git diff --check` PASS。

### 精确修改文件

以下24个源码/测试/契约文件，另加本入口文档；6个新文件为两个execution_context Go文件、两份对应Go测试、HTTP PG测试、前端ReviewExecutionContext测试。完整SHA-256清单：`/private/tmp/xi-execution-context-files-20260920.json`。

- `api/openapi/prd2-v1.yaml` — `6288e5dfbfa190ded0582d18eebc5d2776b95661c7338e1366c4d15a562824f9`
- `frontend/src/assessmentTypes.ts` — `398781859195351b3498ca581e09d15e5c2b7e4770d49f50d4e6a2a95d438692`
- `frontend/src/ExecutionDetailPage.tsx` — `a98142df7e2c3ff644d8d2c323d7347908fa382bf61e5571412831b6bc9e2fc0`
- `frontend/src/ExecutionRuntimePanel.tsx` — `57cadd09644671fa18930b55a82cb5aeb80e67e30133b15ff422590e6e56dd0c`
- `frontend/src/RuntimePage.tsx` — `00af191ade12d5623c7c36cb49f85f28e7b4329a5e1d274ab28c6c095367a89e`
- `frontend/src/ReviewStart.tsx` — `cb6ed7d799734ef90b77f7ecf7453a530125463b8f2b2bb3494401830c1dbc71`
- `frontend/src/ReviewBasisView.tsx` — `f4a75d9319e04ccbad653dde658a0682f0db0267a20072055fd8acf0a2291353`
- `frontend/src/ExecutionReadingInheritance.test.tsx` — `08b3c9191848d023310153636022660155011dbd4f15f93e114b351d65588735`
- `frontend/src/ReviewExecutionContext.test.tsx` — `5d4989f2a5fdad1cde230e3fff2eef10556d5c69988c7b71d45a22193ad07bac`
- `internal/workspace/assessment.go` — `d5aef9a146756f8faa87f99d1679fd2ce62db196410437add60e81c82440e759`
- `internal/workspace/execution_context.go` — `5b8e7937ea17867dba6d96f1a45c566fe14881ba816e864833d0142a42f0e483`
- `internal/workspace/execution_context_test.go` — `ae68937fe79459ccfcdecbfe9e30cb29ecf07dfe0b57693dff2214d03823795f`
- `internal/workspace/pack.go` — `4acab729c8055576b490af74a57f233b2ae181be60c14dddf455f79ab4eead16`
- `internal/db/finding_assessment_basis.go` — `8c5bf9d008bb9ecffa5d47807c4e21aec8683f1713660ce6487ca2dae049080e`
- `internal/db/finding_assessment_store.go` — `4685cdccae43bc5a3677d3798d311e9eca84a0934752834bfd2d3b4f1c0227b8`
- `internal/db/finding_assessment_restore.go` — `36dffc25e513548cffd5f963a30af8a376473158faa716e929367f98558bd0a0`
- `internal/db/review_execution_context.go` — `aed17c3aa667c7a499ea4e9c0284ee24a173acfc737eadeed777a651eaef1479`
- `internal/db/review_execution_context_postgres_test.go` — `db62aec2cf1bf8cb574c6d2d06966baa33804df2a4b1374d8fd1364f40ea1faf`
- `internal/db/workchain_scope.go` — `0b23ecf79875cffea75902af12e7b408bc5babd6be67dcf49ad662bc49860318`
- `internal/db/workbench_store.go` — `d4a10a21f8207824673c1fa589814c34ac28dd7a3b2d07283e2ea286eb00f63b`
- `internal/db/workbench_sources.go` — `db8f0b6d16dfe0561cf04818092f3611fb55f078519b231fe9bdd403d0b86a89`
- `internal/db/workbench_purpose.go` — `60a3d897e8162a41e2211d331362f303bcd29a08f3e9c12050a2a3e1c36d5a18`
- `internal/db/runtime_readings.go` — `5bd6a8e9ca27edef1a62f90da105d77d7917b6b6bd797028b65d1f61a2886285`
- `internal/api/review_execution_context_postgres_test.go` — `cce3b974bbf2da727fe3c33ffbd6dbca77f96a524cfb5bb9244fa8b56542a450`

### 待总体安排的真实验证（本任务未执行）

前置：通过既有准入的隔离PG16/数据库身份scope、项目既有migration及测试工厂、已有合成source-facts/I-01/runtime/resource夹具；HTTP套件还使用正式native workspace/reader/importer角色及TLS/session/CSRF中间件。沿用正式测试工厂；不要在M4凭据不明时直接运行。未改`internal/api/workbench_browser_postgres_test.go`，保留UR所有权。

1. `go test ./internal/db -run '^TestReviewExecutionContext(AtomicDurableReplayAndRestore|FailuresLeaveNoPartialRows|ResourceOnlyRemainsLegal|ExpiresDuringLockWait)$' -count=1 -v`：4顶层/18子场景。正向原子写与cutoff、无推定Evidence/Gap；删除两份临时reading后原回执重试、后续review/progress、seal/历史restore及撤权后拒绝；16类首次失败零写（owner、过期、费用成员、执行/as_of/request、资源hash/tuple/成员、晚到revision、歧义映射、grant/manifest变化及最终session拒绝）；creation advisory和scope label两类真实PG锁等待。锁测试先观测`pg_blocking_pids`，缩短隔离夹具deadline、确认DB时间已越界再解锁，检查整套Case/Finding/links/action/label/receipt未变；caller now故意滞后，不能作为期限依据。
2. `go test ./internal/api -run '^TestReviewExecutionContextHTTPRejectsInvalidAndUnauthorizedWithoutWrites$' -count=1 -v`：正式HTTP/native角色下的新字段缺资源、重复/未知键、CSRF、reader写入、不可见引用零写，以及旧无context命令成功、不制造执行关系。这是HTTP合同边界测试，尚不是正向浏览器整链。
3. 相关回归：`go test ./internal/db -run '^(TestResourceReviewFullChainAndHistoricalRestore|TestRuntimeAssociationsFreezeIndependentGrantsAndFullIdentity|TestRuntimeReaderWithoutEconomicPermission|TestReviewExecutionContext.*)$' -count=1 -v`，再按当前项目门槛运行受影响native-role/restore套件。既有原失败的历史schema身份7文件候选独立保持，未用本地编译替代它的Target验证。
4. ECS锁定Node22.23.1/npm10.9.8的前端回归与真实浏览器费用→执行→资源复核→案件→返回、最终同版资产/部署，由总体安排已有授权步骤。本轮未生成dist、未部署/启停服务、未访问远端，因此不宣称Target/External Integration/Production或整体交付通过。

原13项/F/PX/V/A0/S/TD及CC/OpenClaw总体范围继续保留；本Local子项不关闭真实客户链。以下保留上一阶段事实和已放行设计，不作为新的待批准门槛。

---

## 2026-09-20 前一阶段记录：费用阅读连续性Local交付及v2实施时状态（已由顶部结果更新）

- 前端费用阅读连续性已获总体Local验收；以下该阶段结果与哈希为实施前快照。当前正实施可选执行关联，后端不再处于待审状态。最终期限复核已移入现有commitWorkspaceTx最后授权检查包住的提交回调，在scope label所有等待之后执行；相关真实PG负例待编写及Target执行。

- 唯一源码：`PRIVATE_HOME/.codex/worktrees/3a2b/X-Insight/output/xi-b-recovery-20260913/source`；HEAD `3552fadffd6e5be72625e99fd890fa6192cea0d3`，本轮未提交。当前Session `01a0bf2a-0897-7ec2-857c-4cc617935501`；总体 `01a0a68e-5141-7482-a9b1-d426cb53fec7`。本轮未启动sub-agent、联系旧主管或操作其它任务。
- 开工已有27个tracked改动及4处untracked路径。开工哈希清单38文件（含展开的未跟踪历史夹具及本次待改文件）；回读仅四个既有前端源码和本入口变化，原WIP（包括`ExecutionRuntimePanel.test.tsx`）逐文件哈希不变。新增文件仅导航模块和两份测试。未触碰原7文件打包候选、历史身份补正、后端/权限/schema、dist、凭据或远端。
- 总览→专题允许重新建立reading，保留固定起止及各自cutoff，此处不列为缺陷。原13项/F/PX/V/A0/S/TD与后续CC/OpenClaw范围继续保留；本Local子项不关闭真实客户链或整体交付。

### 已实施前端

1. `frontend/src/workbenchNavigation.ts`：新增小型导航引用合同及校验，仅保留owner身份引用、reading ID、固定期间/筛选、维度/模式/选中贡献引用、已加载页数及可选相关运行reading引用。不保存金额、证据正文、权限证明或服务器资料快照。GET reading与当前session重新核权；身份变化、坏引用、拒绝或已过期明确失败。
2. `frontend/src/App.tsx`：将上述引用随费用→执行→案件→返回的history entry传递；刷新后无需原组件内存即可恢复。总览进入专题继续按原设计新建reading。旧内存快照兼容入口保留，浏览器history不写其数据。
3. `frontend/src/WorkbenchPage.tsx`：恢复原reading后从正式GET接口重新读取汇总、贡献、已加载分页及所选明细，保持维度、模式、时序粒度、期间和范围。失败不静默POST新reading，只有显式“按当前权限重新建立阅读”才POST；scope变更及迟到响应不复活旧资料。费用明细进入执行时URL明确带原reading.cutoff与所选evidence引用，避免执行页默认为新的读取时点。
4. `frontend/src/ExecutionDetailPage.tsx`、`ExecutionRuntimePanel.tsx`：传递费用导航引用，用户读取资源时先核原费用reading与当前身份；继承服务器返回的准确固定起止、来源/费用项目筛选，再限定同一执行来源。可显式调整期间，项目限制不丢失。费用贡献的模型/用途等不能直接映射为运行过滤，页面明确说明，运行reading独立cutoff且不改变费用分母。资源reading引用可在刷新时经GET恢复，过期/撤权无宽范围降级。原严格execution/request/source/membership校验保留，取消创建与关联请求。

### 验证与精确候选

- M4 Node **23.11.0** / npm **10.9.2**；现有依赖TypeScript7.0.2、Vitest4.1.10、Vite8.1.4、jsdom29.1.1。未安装或改全局工具。项目锁定Node22.23.1/npm10.9.8，尚未在该ECS工具链复跑，不标为锁定环境通过。
- `node frontend/node_modules/typescript/bin/tsc -p frontend/tsconfig.json --noEmit --pretty false`：最终PASS。新增测试首轮缺两个必需夹具字段导致类型失败，补齐字段后通过，未放宽类型约束。
- 首轮六文件定向回归 **70 PASS**；随后补过期/坏引用/源范围负向。最终在frontend执行`node node_modules/vitest/vitest.mjs run --coverage --reporter=dot --coverage.reportsDirectory=/private/tmp/xi-reading-coverage-final-20260920`：**24文件、263测试PASS，0 FAIL/0 SKIP，8.44秒，退出0**。
- 覆盖率Statements81.16%、Branches72.14%、Functions76.59%、Lines83.63%，均超过项目69/60/71/71门槛。最终日志`/private/tmp/xi-reading-full-final-20260920.log`，覆盖摘要`/private/tmp/xi-reading-coverage-final-20260920/coverage-summary.json`；`git diff --check`通过。
- 新增`WorkbenchNavigation.test.tsx` **11项**：App费用→执行→案件→重挂载→返回、无数据持久化、分页/选中项恢复、403/409/410、身份/范围变化、迟到响应、坏引用、恢复中到期；`ExecutionReadingInheritance.test.tsx` **9项**：精确期间和项目继承、显式调整、独立运行reading恢复、原reading拒绝不降级、迟到创建取消、运行reading过期、源范围不匹配。App重挂载是组件模拟刷新，不冒充真实浏览器或数据库整链。
- 未执行：真实浏览器、ECS锁定工具链、Go/PG、历史schema原失败、后端持久执行关系、生成资产及同版部署。后端关联还未修改，当前前端引用不能替代持久案件关系。

| 最终源码路径 | SHA-256 |
| --- | --- |
| `frontend/src/App.tsx` | `474ec6e2e7e4c709c0d08b3c570e72453f708693a7832961d2b010b72a69b302` |
| `frontend/src/WorkbenchPage.tsx` | `b4b732655660ec803b198124aafd09ac05c088c5280810a79c16ee378e5ab860` |
| `frontend/src/ExecutionDetailPage.tsx` | `0c7da0438ff6ed2770188820d221cdb25adf348d19172f2cfe73ef7be0aebc4a` |
| `frontend/src/ExecutionRuntimePanel.tsx` | `141c3a65000302331add1e34cd401ba5004625ef05ca45045f625ab1255c44ee` |
| `frontend/src/workbenchNavigation.ts` | `c9bcc0a8ba4cd162f03b898e6fff6eff36d6dc569ce8d2f77aefb94f793d3bc0` |
| `frontend/src/WorkbenchNavigation.test.tsx` | `697c85f4e7a1da506bbb622901a33b950db0803df3e766955c1b9630d3e0dd5f` |
| `frontend/src/ExecutionReadingInheritance.test.tsx` | `0fb4495443107eab48bb1da8de4cac8bbcb9013b421278a77f0bf5c94c400f88` |

### 后端关联合同修订 v2（总体已放行，正在实施；以下为通过的设计边界）

总体已接受同事务写现有case_executions、资源-only保留、receipt不回填和label/版本/回执原子性；明确不接受用服务端now代替原执行as_of。本节替代此前初稿：不自动扩张Evidence/Gap关联，也不将sourceEconomicJoinSQL称为hash等值证明。

**最小输入与两个时点：** 在现有`ReviewCreationCommand`追加可选`execution_context`（pointer + omitempty），仅本批从费用执行详情发起且选择资源的start_review使用：`workbench_reading_id`、`execution_id`、`execution_as_of`、`runtime_reading_id`、`runtime_request_ref`。原费用入口本次已用服务器费用reading.cutoff打开执行详情，因此服务器必须核对`execution_as_of == workbench_readings.cutoff`，并核execution属于该费用reading冻结成员。这将执行cutoff绑定服务器已存阅读，而不是接受裸as_of。资源reading独立cutoff从runtime_readings取得，不能替代execution_as_of；预览/回执明确分别表达两个时点。非费用直接入口没有该证明时继续原资源-only，不伪造同一上下文。没有context的历史/当前合法复核完全保持原合同。

**preview与submit：** `ReviewStart`从实际执行详情已返回并写URL的as_of、原费用reading引用和已验证runtime关联构造context；仅在选中本执行的资源时附加。服务器同一scope/事务读取并验证：当前actor owns两份reading，未过期，当前角色及grant仍允许；费用冻结成员含该execution；`runtime_reading_economic_members → workbench_economic_facts → runtime_reading_requests`给出唯一精确execution/request成员；所选资源每一项均存在于该reading/request的`runtime_reading_resource_members`，完整reporter(source/instance/org/project)/record_ref/revision及不可变record_hash逐一吻合，资源完整target tuple与request吻合。资源原有当前双侧scope校验和scopedExecutionRequirement继续生效。sourceEconomicJoinSQL仅为既有连接条件；如经济字段需hash校验，逐项比较冻结锚和实际evidence hash，不能把该join自称为hash证明。

**预览绑定和规范化：** NormalizeReviewCreation严格校验context的字段、ID与UTC截止，拒绝未知/缺失/重复字段；无context不增加必需字段、不改变旧规范字节。预览在已解析ReviewBasis增加可选resolved_execution_context（包含规范执行上下文和独立runtime cutoff/membership引用），纳入当前expected_basis_digest；submit在锁后重新解析并比较，不能只校验前端传入digest。新字段使用omitempty保证旧ReviewBasis/Command/Receipt无context时原canonical JSON、请求hash和历史digest保持不变。前端preview采用服务器规范结果，submit使用同一context；同operation_id修改context按原request_sha256冲突处理。

**持久事务和原子性：** 在`CreateReview`既有scope授权/锁序内完成context验证；`insertCreationReferences`后、原`touchOpenCase`前写`case_executions(case_id, execution_id, as_of, actor, added_at)`，as_of为已核对的原execution_as_of，added_at仍为真实创建时间。不调用另开事务的AddCaseExecution、不新增表、不新增GRANT。case scope labels必须纳入新增execution的requirements及digest，case version只推进一次；finding/action/资源引用/execution关系/label/receipt任一步失败全部回滚。当前scope不允许context时明确拒绝带context请求并要求用户重新预览；不能静默丢掉context后提交，用户仍可显式选择原资源-only路径。

**过期/撤权/迟到与回执重放：** 新提交在获得必要锁之后以数据库当前时间重新核两份reading期限及当前grant/session，再在原commit检查点确认；preview后过期/撤权拒绝且零残留。冻结成员不随迟到源记录或新修订重选，原资源hash保持，后继变化按既有重评提示。原操作失回执重放先沿现有持久receipt+规范request hash命中，重新核当前案件/执行/资源scope及session后返回原receipt；已成功操作不因短寿命reading之后过期而无法找回，也不重新写关联。读取当前已撤权则仍拒绝，不因旧receipt绕过权限；不向旧receipt/旧案件回填context。

**历史兼容与恢复：** 原JSON省略context（或显式null）都按nil规范化并保持旧序列化字节；旧pack/receipt/action验证对无context走原路径。带context记录在备份/恢复和pack一致性校验中核`receipt.Command`、解析basis、case_executions精确execution/as_of、scope label和case版本/操作hash一致；历史恢复校验不要求已过期/已清理的短寿命reading仍存活，也不以历史actor当前授权判断历史正确性。只依赖持久case关系/不可变已采用引用/receipt中的规范解析结果；在线读取仍核当前用户权限。不能承诺新context包能由不认识该字段的旧二进制恢复或回退，按现有支持矩阵准确拒绝，不能放宽旧decoder。若实施发现无法在现有历史验证规则中完成上述绑定，先回报具体合同差异，不静默调整版本。

**精确改动面与验收：** `internal/workspace/assessment.go`及其basis/pack校验、`internal/db/finding_assessment_store.go`及scope/恢复验证的必要helper、既有API/OpenAPI合同、`assessmentTypes.ts/ReviewStart.tsx/ExecutionDetailPage.tsx/ExecutionRuntimePanel.tsx/RuntimePage.tsx`及对应测试；不触碰UR、财务事实写入、schema/权限或宽泛自动关联。新增真实PG/HTTP验证同普通用户正向持久关联/刷新重开原as_of、无context资源-only、跨source/instance/org/project同名request拒绝、resource hash/revision/cutoff篡改、费用或runtime reading过期、授权竞争、失回执重放与context改变冲突、事务故障全回滚、旧JSON/旧receipt恢复及新context恢复/篡改拒绝。既有resource-review/scoped-workchain回归保持；总体放行后才实施。

### 下一步与范围

前端Local子项已交，可由总体安排精确七个前端文件在ECS锁定工具链复验及正式浏览器正向链；这七个前端文件是本轮新增改动集，与此前冻结的“历史身份六文件＋UR驱动”七文件包不同，未改原包。后端合同v2等待总体独立放行，不向用户重复询问产品语义。以下9月11日原文仅为历史，不能恢复其路径、环境或主管调度。

---


2026-09-11。当前目标仍是第38份的13项与适用同版本验收。恢复时先读本节，只沿相关链接补充事实；历史报告保留原状态。

## 当前事实与下一动作

- M4活动工作树 `/private/tmp/xinsight-xi-a1-source-reading-20260910` 仍是基线 `ece4d074e0c7a9b2dd01650fb2ec3b81065a983d` 加WIP；**当前交付/恢复入口：新A两项修复交付（`output/xi-a-managed-offline-20260911/A-MANAGED-OFFLINE-REPAIR1.md`）**。最终提交、制品、环境恢复和经理结论以该入口的实际记录为准；原R35收口（`output/xi-asus-g1-20260911/R35-G1-FINAL-CLOSEOUT.md`）保留。
- 华硕最终commit `7bf683b55337a6e7f7bd957ce8aadb2227d988c0` / tree `b3eb9ac22fb474d158752319577ab4b5098402c8`。完整2,057项树、原父链和1,265项历史blob/mode核验通过；792项已验源码摘要仍为`a36cd812270dec6cb0c2fdb752fb51092d8509543a6bf0b93db26722a8470806`。原37Go包/154前端测试及实际产品浏览器/恢复证据有效；主管已接受R35 Local完整交付；最终commit二进制及嵌入资源增量也已独立核对，M4镜像同步单独等待。
- 主管已接受的原生Git整包1GiB预算独立于G1主管45GiB准入，覆盖历史、checkout、对象、后续二进制、校验与留存；当前已知文件约280.24MiB。原输入、完整/增量bundle、失败及预提交证据均保留；M4无本地bundle，HEAD/index未变。
- M4镜像同步仍独立等待；旧准入是**21GiB+128MiB**，执行时须按最终增量重新核完整预算和WIP。最近读数21,585,661,952B低于21GiB保留线，不能在M4构建、导入bundle或更新Git。轻量源码与文本证据可继续，本地dist/schema生成物仍旧，不作为新A制品来源。
- 新A候选 `4c814eb558a9148698986cbffe2621a5973060bc` / tree `d24674033f07b950fe641cda90179de4928fe2ba` 已经经理独立核对制品、迁移恢复、CLI/TLS、页面权限与金额隔离，但整包暂不接受：A-M01授权行锁等待期间到期仍创建预约；A-M02缺少独立offline预检。原交付（`output/xi-a-managed-offline-20260911/A-MANAGED-OFFLINE-CLOSEOUT.md`）及经理反例/原生dump保留。当前两项修复已有定向实测通过：锁后单独读DB时间；`import-source-facts --check`严格输入校验+只读当前登记/操作绑定，15个真实CLI检查全部业务表与序列不变、源请求0。最终回归与经理结论见当前交付入口。
- 返修沿 `4c814eb5` 完整父链，不改变固定合同、schema32及双方完整12GiB预算。Windows Git仍为`git/a-managed-offline`，Linux源码为`/opt/xi-validation/sources/a-managed-offline`。修复最终身份由Windows `transfer/a-managed-delivery-repair1/source-binding.json`、`evidence/a-managed-git-repair1/result.json`、`transfer/a-managed-runtime-repair1/runtime-binding.json`绑定；恢复记录为`evidence/a-managed-repair1-restored.json`。未变前端/页面及历史验证按精确源码复用，原[冻结v2](XI-A-MANAGED-OFFLINE-PLAN-20260911.md)未改。新A正式接受后再接F；不联系UR。
- D2/D3具名授权已核对总体原始role=user记录（09-11 03:12:44Z，第10254行），无需重复批准。后续只在实质边界变化时升级。经理“X-insight派发并验收迭代任务”=`01a0822d-9593-7260-87a4-0d3001400de9`/local，发送交付及实质阻塞摘要已有持续授权。
- A0未实施；F依赖R35闭合、新A受管/offline及环境完整准入，可先于A0。S原规模/留存及适用A0仍约束最终V；新A/B/D等独立工作按自身授权接续。G1实测不能冒充F/G2完整并发证明。准备v2及主管决定通过交付入口按需定位。

## 每个完整包实际采用的工作方式

1. 完整包开始前核完成条件、硬依赖与独立项；预算覆盖实现/缓存、回归、双方迁移恢复与验收、必要留存及停止余量。未知必要项列缺口，不能填0或拆小包制造准入。长期规模缺口继续约束最终验收，不阻塞无依赖的工作，也不预购未知终局容量。
2. 先定位字段/标题/行，再抽取；原日志留文件。批量调用在回传前分别汇总，按**合计**控制外层输出；不能仅设置每个子工具上限后原样返回全部结果。截断后缩小到相关片段，不重读全篇。完整合同首次阅读按实际需要保留。
3. 交付前一次检查：目标/规模/留存覆盖、硬依赖、资源完整性、授权与版本身份分离、证据绑定。Git包核实际父链、未受影响历史blob/mode、已验源码映射与精确生成物替换。保留迁移、权限、恢复及针对性的独立审阅。
4. 交付只报**变化、证据入口、未完成项、确需决定的事项**。同一完整包做完再交；只有实质阻塞或边界变化提前报告。

## 如何判断是否有效

- 历史基线见 用量汇总（`output/xi-a1-purpose-r35/workflow-usage-baseline-20260911.json`）。2026-09-10 00:00至09-11 06:56（北京时间，含06:56分钟），按 `token_usage_record.response_id` 去重；不累计相互重叠的thread/turn totals。2,011响应，输入中位154,848/P90 225,545，缓存95.31%，输出1,898,947（含推理690,369），23次压缩，1,992工具回包中171个含明确截断标记。既往华硕初稿有1次实质集中返修；v2准备审阅已通过并回交总体，不代表资源准入或产品验收通过。此汇总仅为XI单任务历史基线，收益仍待实际同类完整包比较，不为测量增加实验或任务。
- [离线统计](../../scripts/xi-session-usage-summary.py)只读日志，参数为路径、带时区的`--start`/`--end`（左闭右开），完整包可重复指定`--turn-id`。新增回包UTF-8字节分布和最大5项的工具名/日志行号，不回传内容；字节不是模型token。对比响应数、输入分位数、输出、截断及实际包耗时，人工注明目标/规模/验证种类和实质返修次数。经理消耗另列，响应跨度含等待。
- 下一次**实际同类完整交付**做一次前后观察，不为测量重复执行产品或制造审批。尽量保持模型/推理设置、目标复杂度、证据量和验收层次一致；差异显式注明。整体历史混合样本只能作背景，不能与一个小修订包直接计算“优化率”。没有可比完成包前，结论是“执行方式已调整，收益未验证”。
- 新上下文的稳定交接点是R35候选身份与经理结论固定、剩余同步项清楚。若用户明确切换，只带本节目标/工作包、源码身份、有效证据、授权与阻塞入口，保留旧任务。当前未新建或迁移任务，不能声称已加载上下文缩短。

缓存只复用输入处理，输出仍重新生成，不能把命中率换算成浪费比例或账单；见 [OpenAI缓存说明](https://developers.openai.com/api/docs/guides/prompt-caching)。本入口只记录当前执行约定，不修改全局指令、记忆、模型、平台上下文/压缩策略或主机资源。
