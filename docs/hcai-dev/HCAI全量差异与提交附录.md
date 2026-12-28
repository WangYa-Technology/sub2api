# HCAI 全量差异和提交附录

## 2026-12-28 · 0.2.33-hcai 候选

上游 `efc24fdc0`、第一父 `5bb871cd8`，相对上游 460 条、相对 dev 1050 条非 docs 差异。见[双向清单](上游净差异清单-0.2.33-hcai.md)。旧候选不作第一父，历史快照保留。详见[合并记录](上游合并记录-0.2.33-hcai.md)。

## 2026-11-27 首页页脚定制增量（基线 `169d306c0`）

本次源码范围为 `frontend/public/hcai/page.html`、`frontend/src/views/HomeView.vue` 及中英文 `frontend/src/i18n/locales/{en,zh}/landing.ts`。改动为公司版权与现有法律页面链接，历史上游基线与统计保留。行为及验证见 [HCAI 自定义功能清单](HCAI自定义功能清单.md)。

## 0.2.25-hcai 待提交新基线（2026-11-24）

固定上游 v0.2.25 `348997267d756eab5729bb6b78a275a15d18796a`；HCAI 第一父 / runner origin/dev `dee69dba9c8c25aa55ab3a74ba81f7ad7e08bb70`；共同祖先 v0.2.24 `5c2982a81b46e2142d0143d2f83c1ce9c4da1d24`。保留待提交双亲合并，无本轮最终 CI/正式 Release/部署证据，不改写以下历史快照。

相对上游完整非 docs 净差异 449 条，相对第一父增量 93 条；上游变化 91 条、定制交叉 29 条，完整路径和可复现命令见[本版净差异清单](上游净差异清单-0.2.25-hcai.md)，不省略测试、Wire 生成文件、锁文件或有意删除的工程文件。317 个 HCAI 与 305 个上游 SQL 原样保留，包括 12 个 HCAI 专属完整文件名；无迁移变更，构造函数/Wire 不变，websocket 模块更新但前端工具链/锁文件不变。

本轮 HCAI 新适配为 upstream_quota_query.go 的新请求头 context 接口及去除入站身份、upstream_quota_query_test.go 的身份头隔离回归；仓储接入上游 settings/group 参数同时保留身份/历史保护，新增分组并发测试使用完整历史快照。没有旧 HCAI 非文档净差异整文件归零；同步开关循环仅等价吸收旧 hunk，不认定整个模块被吸收。逐 hunk 及语义证据见[合并记录](上游合并记录-0.2.25-hcai.md)、[部署前审查](部署前审查-0.2.25-hcai.md)、[待发布记录](版本发布记录-0.2.25-hcai.md)。业务测试与构建待受信任提交步骤，不引用历史通过结果冒充本轮成功。

### 2026-11-24：0.2.25 候选验证修复范围补充

以上 449/93 为初次候选快照，保留不改写。本轮同一固定双亲恢复后，仅新增 `frontend/src/views/admin/__tests__/AccountsView.sparkShadow.spec.ts` 的旧布局断言适配，无生产文件修改；相对上游非 docs 净差异变为 450、相对第一父增量变为 94。原完整列表及本轮追加路径见[版本净差异补充](上游净差异清单-0.2.25-hcai.md#2026-11-24候选验证修复后的范围补充)。原始全量 Vitest 3270 通过、1 失败；修复后定向测试受 pnpm SQLite/registry 限制未执行，完整前后端门槛保持，详见[合并记录](上游合并记录-0.2.25-hcai.md#2026-11-24恢复候选后的前端验证修复)。

## 0.2.24-hcai 待提交新基线（2026-11-21）

上游 v0.2.24 固定 SHA `5c2982a81b46e2142d0143d2f83c1ce9c4da1d24`，第一父 origin/dev `953645ea6c099ab059e00d8acb8a08fbb588c424`，共同祖先 v0.2.23 `5af9afb588c4b014b3df9db7d4073af1f8ae01b6`。当前双亲 merge pending，尚无新合并提交、PR 或 Release 证据。

相对上游完整非 docs 净差异 446 条、相对第一父应用/工程变化 192 条（含缓存与 DB-only 刷新语义修复及回归），30 条旧定制交叉路径在[本版完整净差异](上游净差异清单-0.2.24-hcai.md)逐一列出；附录不省略测试、生成文件、删除路径或锁文件。保留 12 个 HCAI 专属完整 SQL 文件，第一父 317 个 SQL 全部不变；无迁移/依赖升级。

新增 HCAI 适配为 backend/internal/service/ops_token_stats_cache.go 的 v2 键隔离及 backend/internal/repository/ops_repo_token_stats_cache_integration_test.go 的旧均值缓存共存回归；另在 oauth_refresh_api.go 及 oauth_refresh_api_test.go 补齐 DB-only 租约的落库时间预留与 60s/19s 回归（待执行）；上游加权 TPS、NewAdminService 配额依赖/Wire 与 OAuth 轮换保护同时保留。Ultra Fast 文案仅冲突 hunk 等价吸收，没有整个历史定制模块被证明可删除。处理依据、有限验证与待提交步骤检查见[合并记录](上游合并记录-0.2.24-hcai.md)、[部署前审查](部署前审查-0.2.24-hcai.md)和[待发布记录](版本发布记录-0.2.24-hcai.md)。下方各版历史快照完整保留。

## 0.2.23-hcai(fix1) 新基线（2026-11-19）

上游正式标签解析提交 `5af9afb588c4b014b3df9db7d4073af1f8ae01b6`，合并前远程 dev 为 `fe49e19c58b6a5aa8bead0d966eb3cd2c914e5b0`；本地 HCAI GPT-6.2 修复提交 `2438ff3422d96a6a3c6fe6b87c1a8eae3fbfb59f` 作为合并第一父。11 个旧定制路径与上游更新交叉；完整非文档净差异的可复现命令、交叉路径见[0.2.23 净差异清单](上游净差异清单-0.2.23-hcai(fix1).md)，冲突、语义审查和迁移见[合并记录](上游合并记录-0.2.23-hcai(fix1).md)。下方“本地未提交”描述保留为修复初始阶段的历史状态；当前候选状态以上述记录和[发布记录](版本发布记录-0.2.23-hcai(fix1).md)为准。

## GPT-6.2 指令缓存本地增量（2026-11-19）

以 `dev` 的 `fe49e19c58b6a5aa8bead0d966eb3cd2c914e5b0` 为本地修复基线，新增 HCAI 网关行为差异：`backend/internal/service/openai_codex_transform.go`、`openai_gateway_forward.go`、`openai_gateway_messages.go` 及两份对应测试（`openai_responses_instructions_echo_test.go`、`openai_compat_model_test.go`）。该差异尚未提交、未进入正式 0.2.22-hcai Release，也不替代下方 0.2.22 全量净差异快照；后续合并上游 0.2.23 时按[修复记录](GPT-6.2指令缓存修复-2026-11-19.md)逐路径保留或判断是否被上游吸收。

## 自动化治理增量（2026-11-18）

以共同基线 `fc32c53a5e7555eab4dc0082664b8e4e97b57f81` 为参照，本轮 `9555a1172`、`00641052e` 及后续修复只涉及 `.github/` 与 `docs/hcai-dev/`，不变更 0.2.22-hcai 应用代码净差异或上游归属。新增工作流、脚本和 CODEOWNERS 的范围及远程验证见[自动化实现记录](上游同步自动化实现-2026-11-18.md)；下方 0.2.22 历史快照保留。

## 0.2.22-hcai 新基线（2026-11-18）

上游`b0fa9f3e6eeab1968a53e1289b69daa4bb40ca2b`，合并前HCAI`5b822bd9d42f6a929f547920a80c3de28e44dec3`。完整非docs差异及46个交叉路径见[0.2.22净差异](上游净差异清单-0.2.22-hcai.md)，15个冲突与语义/迁移/验证见[合并记录](上游合并记录-0.2.22-hcai.md)。此前fix1审查和部署证据按历史日期补录，非本版部署；下方历史基线保持。

## 0.2.20-hcai 新基线（2026-11-07）

上游 `dab829a4e9b7d1cc307189aea8b0319eb29e29d0`，旧 HCAI `eeaa5c127f9ce34e2ff66b403c157c878195c31f`。本次完整净差异与交叉路径单独保存在 [0.2.20 净差异清单](上游净差异清单-0.2.20-hcai.md)，逐冲突方案/迁移/验证见 [合并记录](上游合并记录-0.2.20-hcai.md)。保留下面历史快照，不将其宣称为新版本线上验收。

## 0.2.19-hcai 增量快照

日期 2026-11-01；HCAI dev 基线 `fcd295a8036d14c3812a50273c9c2e71ccdbd3f2`，上游 `dece26153621959ccd7635814f4b2d08304e681a`。7 个显式冲突逐项兼容，38 个定制路径与上游更新交叉。保留身份探测/并发保护，适配 Grok SQL fixtures；调整图片固定价提前返回位置，保留渠道 token 展示优先且不改变扣费优先级。详见[本次合并记录](上游合并记录-0.2.19-hcai.md)与[完整非文档净差异](上游净差异清单-0.2.19-hcai.md)。历史快照保留。

## 0.2.18-hcai 增量快照

合并基线为 HCAI `36ba9b1dcc8840472180119d9999ffd0e9e4d39b`，上游为 `v0.2.18`（标签对象 `de86961b627e48db75d61fff8c05535d44a00cbe`，解析提交 `ac1b8f1271be0d674fa6f074403c1410f30a3a81`）。9 个显式冲突逐项处理：保留 HCAI 统一 CI/Release 工作流、品牌 README、Node.js 安全固定版本和 `-hcai` 版本后缀；合入上游 pnpm 安全 overrides。新增 Vertex 配额、Gemini 生图迁移 246、流式计费收尾、调度缓存和图片下载安全修复；Grok 4.7 Fast 还包含真实上游标准费率变化。详见[上游合并记录-0.2.18-hcai](上游合并记录-0.2.18-hcai.md)及[上游净差异清单-0.2.18-hcai](上游净差异清单-0.2.18-hcai.md)。本节仅为合并快照，保留下方历史基线。

## 0.2.17-hcai 增量快照

日期 2026-10-19；HCAI dev 基线 `ff95b8ced213eb092264f3c3d83d7b412fe99a4c`，上游 `060d0160417782cd962a0c7f460f6cd4565d4916`。四个显式冲突为三份 README 和 VERSION；13 个原定制路径与上游更新交叉。保留历史快照，见[逐项冲突方案](上游合并记录-0.2.17-hcai.md)和[完整非文档净差异](上游净差异清单-0.2.17-hcai.md)。

## 0.2.16-hcai 增量快照

日期 2026-10-13；HCAI dev 基线 `32beae0962bd1cfdb0e794dea2637862c1f84ffc`，上游 `01842576b3d5c1e2545b5a99ad555d36e28ed306`（v0.2.16）。3 个冲突涉及版本、Wire 生成和 endpoint 常量，新增分组语言与缓存路径的同时保留定制链路；Wire 从源重新生成。36 个原定制非文档文件与本次更新交叉。详见 [冲突及验证](上游合并记录-0.2.16-hcai.md) 和 [完整非文档净差异](上游净差异清单-0.2.16-hcai.md)。旧版快照保留，上次发行后补记单独归于 0.2.15 记录。

## 0.2.15-hcai 增量快照

HCAI dev 基线 `126840caa97bbbe90e2561434a1f16bd9ea9e728`，上游 `f2669c8cf62555cd92389b3f55920e9e6e7c6ff2`（v0.2.15），采用双亲合并保留历史。11 个显式冲突逐项处理，三份 HCAI README、统一 CI/发行流程、节点身份和倍率探测保留；新增 TPS 与动态平台目录。Vue 与 Go 安全更新不移除 three、MinIO 或 workspace 配置。

新增 242 平台约束迁移，历史迁移不改写。全部非文档净差异见 [0.2.15 净差异清单](上游净差异清单-0.2.15-hcai.md)；自动合并语义检查和验证见 [本次合并记录](上游合并记录-0.2.15-hcai.md)。下方 0.2.13/0.2.8/0.2.7 历史快照保持不变。

## 0.2.13-hcai 增量快照

本次基线为 HCAI `bfbaa9dc535aa1b28bbc362bf96feb6c56189f12`，上游为 `v0.2.13`（源码提交 `7d0c0067f406c380f0a94cfc3879cdae7049b467`）。本节只记录本轮增量，不改写 0.2.8 历史快照。

- 上游接入 TypeSafe/System One、Claude Reset Credit、充值赠送阶梯、API key 创建限制、billing deleted-key 修复及网关兼容测试。
- HCAI 保留首页/loading、插件管理、模型广场渠道价格优先、双语 locale、CC Switch、中文 README、外链安全、多区域任务和发布保护。
- 两个 `241_*.sql` 文件名不同，迁移器以完整文件名作为记录键；需 staging 复核顺序、校验和与回滚窗口。
- 逐文件冲突、解决方案和验证证据见 [上游合并记录-0.2.13-hcai](上游合并记录-0.2.13-hcai.md)。

## 0.2.8-hcai 差异快照

本节是基于上游 `fd80b08c90b55edcad5b00171b53f08721d30da1` 的新增记录，独立于下方 v0.2.7 历史快照。保留的净定制包括 HCAI 首页/loading、模型广场渠道价优先与中英文 locale、插件管理和兼容范围、外链安全、多区域任务资格/租约、内容审核多端点、支付返利、CC Switch、异步图片/MinIO、WeCom、发布保护及自定义 README。上游新增的 TypeSafe 引擎、OpenCode Go 用量、Claude 版本同步、推理强度倍率和线下提现在 HCAI 版本中接入，但不改变上述边界。

逐文件冲突方案和测试证据见 [上游合并记录-0.2.8-hcai](上游合并记录-0.2.8-hcai.md)。本节不改写历史 0.2.7 基线。

基线：上游 `v0.2.7`（`7484192016807acf55c6ef4f2827d371eb61ec1c`）对比 HCAI `9345eab94`。本表不包含本轮新文档。

配合 [功能总文档](HCAI自定义功能清单.md) 阅读。A=新增，M=修改，D=删除。每个路径均保留，生成代码和测试不省略；路径不存在但标记 D 表示有意删除的上游文件。

## 文件净差异与独有提交

下方前半部为全部 367 个差异路径；后半部为全部分支独有非 merge 提交（含维护、测试和已被上游吸收的历史修复，不可全部视为原创功能）。

```text
A	.github/BRANCH_PROTECTION.md
A	.github/CODEOWNERS
A	.github/pull_request_template.md
A	.github/workflows/amd-linux-release.yml
D	.github/workflows/backend-ci.yml
A	.github/workflows/ci.yml
D	.github/workflows/cla.yml
D	.github/workflows/release.yml
D	.github/workflows/security-scan.yml
A	CONTRIBUTING.md
M	README_CN.md
M	backend/cmd/server/VERSION
M	backend/cmd/server/wire.go
M	backend/cmd/server/wire_gen.go
M	backend/cmd/server/wire_gen_test.go
M	backend/ent/migrate/schema.go
M	backend/ent/mutation.go
M	backend/ent/redeemcode.go
M	backend/ent/redeemcode/redeemcode.go
M	backend/ent/redeemcode/where.go
M	backend/ent/redeemcode_create.go
M	backend/ent/redeemcode_update.go
M	backend/ent/runtime/runtime.go
M	backend/ent/schema/redeem_code.go
M	backend/go.mod
M	backend/go.sum
M	backend/internal/config/config.go
M	backend/internal/config/config_test.go
M	backend/internal/handler/admin/account_upstream_billing_probe.go
M	backend/internal/handler/admin/account_upstream_billing_probe_test.go
A	backend/internal/handler/admin/account_upstream_billing_rate_history.go
A	backend/internal/handler/admin/account_upstream_billing_rate_history_test.go
M	backend/internal/handler/admin/account_upstream_billing_rates.go
A	backend/internal/handler/admin/account_upstream_billing_rates_test.go
A	backend/internal/handler/admin/account_upstream_site_logo.go
M	backend/internal/handler/admin/admin_helpers_test.go
M	backend/internal/handler/admin/content_moderation_handler.go
M	backend/internal/handler/admin/ops_alerts_handler.go
M	backend/internal/handler/admin/ops_settings_handler.go
M	backend/internal/handler/admin/redeem_handler.go
M	backend/internal/handler/admin/setting_handler.go
M	backend/internal/handler/admin/setting_handler_audit.go
M	backend/internal/handler/admin/setting_handler_update.go
M	backend/internal/handler/admin/system_handler.go
D	backend/internal/handler/admin/system_handler_test.go
A	backend/internal/handler/async_image_ops.go
A	backend/internal/handler/async_image_ops_test.go
M	backend/internal/handler/auth_email_oauth_test.go
M	backend/internal/handler/dto/mappers.go
M	backend/internal/handler/dto/settings.go
M	backend/internal/handler/dto/types.go
M	backend/internal/handler/endpoint.go
M	backend/internal/handler/endpoint_test.go
M	backend/internal/handler/gateway_handler.go
M	backend/internal/handler/gateway_handler_usage_test.go
M	backend/internal/handler/gateway_handler_warmup_intercept_unit_test.go
M	backend/internal/handler/gateway_helper_fastpath_test.go
M	backend/internal/handler/gateway_helper_hotpath_test.go
M	backend/internal/handler/grok_media.go
M	backend/internal/handler/image_task_handler.go
M	backend/internal/handler/image_task_handler_test.go
M	backend/internal/handler/model_plaza_handler.go
M	backend/internal/handler/openai_images.go
M	backend/internal/handler/ops_error_logger.go
M	backend/internal/handler/redeem_handler_test.go
M	backend/internal/handler/wire.go
M	backend/internal/payment/provider/alipay.go
M	backend/internal/payment/provider/alipay_test.go
M	backend/internal/repository/account_repo.go
M	backend/internal/repository/account_repo_ollama_cloud_usage_integration_test.go
M	backend/internal/repository/account_repo_ollama_cloud_usage_test.go
M	backend/internal/repository/account_repo_upstream_billing_probe_cas_test.go
M	backend/internal/repository/account_repo_upstream_billing_probe_due_test.go
M	backend/internal/repository/account_repo_upstream_billing_probe_update_test.go
A	backend/internal/repository/account_upstream_billing_rate_history.go
A	backend/internal/repository/account_upstream_billing_rate_history_test.go
A	backend/internal/repository/account_upstream_site_logo.go
A	backend/internal/repository/account_upstream_site_logo_test.go
M	backend/internal/repository/affiliate_repo.go
M	backend/internal/repository/affiliate_repo_integration_test.go
M	backend/internal/repository/affiliate_repo_test.go
M	backend/internal/repository/auth_cache_invalidation_outbox_repo.go
M	backend/internal/repository/auth_cache_invalidation_outbox_repo_test.go
M	backend/internal/repository/concurrency_cache.go
M	backend/internal/repository/concurrency_cache_integration_test.go
M	backend/internal/repository/content_moderation_repo.go
M	backend/internal/repository/content_moderation_repo_test.go
M	backend/internal/repository/github_release_service.go
M	backend/internal/repository/github_release_service_test.go
M	backend/internal/repository/http_upstream.go
M	backend/internal/repository/http_upstream_test.go
M	backend/internal/repository/image_storage_s3.go
A	backend/internal/repository/image_storage_s3_test.go
M	backend/internal/repository/migrations_schema_integration_test.go
M	backend/internal/repository/ops_repo.go
M	backend/internal/repository/ops_repo_alerts.go
M	backend/internal/repository/ops_repo_metrics.go
M	backend/internal/repository/ops_repo_metrics_test.go
A	backend/internal/repository/ops_repo_node_metrics_test.go
A	backend/internal/repository/ops_repo_system_metrics_test.go
M	backend/internal/repository/proxy_repo.go
M	backend/internal/repository/proxy_repo_upstream_billing_probe_test.go
M	backend/internal/repository/redeem_code_repo.go
M	backend/internal/repository/upstream_billing_probe_persistence_integration_test.go
M	backend/internal/securityaudit/prompt_config_store.go
M	backend/internal/securityaudit/prompt_config_test.go
M	backend/internal/server/api_contract_test.go
M	backend/internal/server/middleware/audit_log.go
M	backend/internal/server/middleware/audit_log_test.go
M	backend/internal/server/routes/admin.go
A	backend/internal/server/routes/admin_upstream_quota_test.go
M	backend/internal/service/admin_account.go
M	backend/internal/service/admin_service.go
M	backend/internal/service/admin_user.go
M	backend/internal/service/affiliate_service.go
M	backend/internal/service/audit_log.go
M	backend/internal/service/audit_log_test.go
M	backend/internal/service/auth_cache_invalidation_outbox.go
M	backend/internal/service/auth_cache_invalidation_outbox_test.go
M	backend/internal/service/backup_service.go
M	backend/internal/service/billing_context_schedule.go
M	backend/internal/service/channel_monitor_runner.go
M	backend/internal/service/channel_monitor_runner_test.go
M	backend/internal/service/cn_provider_balance_check_service.go
M	backend/internal/service/cn_provider_balance_check_service_test.go
M	backend/internal/service/concurrency_service.go
M	backend/internal/service/concurrency_service_test.go
M	backend/internal/service/concurrency_slot_cleanup_test.go
M	backend/internal/service/content_moderation.go
M	backend/internal/service/content_moderation_test.go
M	backend/internal/service/dashboard_aggregation_service.go
M	backend/internal/service/dashboard_aggregation_service_test.go
M	backend/internal/service/domain_constants.go
M	backend/internal/service/gateway_multiplatform_test.go
M	backend/internal/service/image_storage_settings.go
M	backend/internal/service/image_storage_settings_test.go
M	backend/internal/service/image_storage_test.go
M	backend/internal/service/image_task.go
M	backend/internal/service/image_task_test.go
M	backend/internal/service/leader_lock.go
M	backend/internal/service/leader_lock_test.go
M	backend/internal/service/model_plaza_service.go
M	backend/internal/service/model_plaza_service_test.go
M	backend/internal/service/model_pricing_resolver.go
M	backend/internal/service/model_pricing_resolver_test.go
M	backend/internal/service/notification_email_service.go
M	backend/internal/service/notification_email_service_test.go
M	backend/internal/service/oauth_refresh_api.go
M	backend/internal/service/oauth_refresh_api_test.go
A	backend/internal/service/oauth_refresh_lease.go
M	backend/internal/service/ollama_cloud_usage.go
M	backend/internal/service/openai_gateway_apikey_item_id_test.go
M	backend/internal/service/openai_gateway_record_usage_test.go
M	backend/internal/service/openai_gateway_usage.go
M	backend/internal/service/openai_responses_item_id.go
M	backend/internal/service/ops_account_availability.go
M	backend/internal/service/ops_advisory_lock.go
M	backend/internal/service/ops_aggregation_service.go
M	backend/internal/service/ops_alert_evaluator_service.go
M	backend/internal/service/ops_alert_evaluator_service_test.go
M	backend/internal/service/ops_alert_models.go
M	backend/internal/service/ops_cleanup_executor.go
A	backend/internal/service/ops_cleanup_executor_test.go
M	backend/internal/service/ops_cleanup_service.go
M	backend/internal/service/ops_dashboard.go
M	backend/internal/service/ops_dashboard_models.go
A	backend/internal/service/ops_dashboard_node_limits_test.go
M	backend/internal/service/ops_metrics_collector.go
A	backend/internal/service/ops_node_identity.go
A	backend/internal/service/ops_node_metrics_test.go
M	backend/internal/service/ops_port.go
M	backend/internal/service/ops_realtime_models.go
M	backend/internal/service/ops_repo_mock_test.go
M	backend/internal/service/ops_scheduled_report_service.go
M	backend/internal/service/ops_service.go
M	backend/internal/service/ops_settings.go
M	backend/internal/service/ops_settings_models.go
A	backend/internal/service/ops_settings_resource_notifications_test.go
A	backend/internal/service/ops_wecom_atomicity_test.go
A	backend/internal/service/ops_wecom_notification.go
A	backend/internal/service/ops_wecom_notification_test.go
M	backend/internal/service/payment_config_providers.go
M	backend/internal/service/payment_config_providers_test.go
M	backend/internal/service/payment_fulfillment_test.go
M	backend/internal/service/payment_order_lifecycle_test.go
M	backend/internal/service/redeem_admin_fulfillment_test.go
M	backend/internal/service/redeem_code.go
M	backend/internal/service/redeem_code_test.go
M	backend/internal/service/redeem_rate_limit_test.go
M	backend/internal/service/redeem_service.go
M	backend/internal/service/redeem_service_batch_update_test.go
M	backend/internal/service/redeem_service_redeem_test.go
M	backend/internal/service/scheduled_test_runner_service.go
A	backend/internal/service/setting_model_plaza_test.go
M	backend/internal/service/setting_parse.go
M	backend/internal/service/setting_public.go
M	backend/internal/service/setting_service_update_test.go
M	backend/internal/service/setting_update.go
M	backend/internal/service/settings_view.go
M	backend/internal/service/update_service.go
M	backend/internal/service/update_service_test.go
M	backend/internal/service/upstream_billing_probe.go
A	backend/internal/service/upstream_billing_rate_history.go
A	backend/internal/service/upstream_billing_rate_history_test.go
A	backend/internal/service/upstream_billing_rates_test.go
A	backend/internal/service/upstream_identity_detection.go
A	backend/internal/service/upstream_quota_query.go
A	backend/internal/service/upstream_quota_query_test.go
A	backend/internal/service/upstream_site_logo.go
M	backend/internal/service/usage_log.go
M	backend/internal/service/usage_log_test.go
M	backend/internal/service/wire.go
M	backend/internal/testutil/stubs.go
M	backend/internal/util/logredact/redact.go
M	backend/internal/util/logredact/redact_test.go
A	backend/migrations/154_add_redeem_code_sale_price.sql
A	backend/migrations/155_affiliate_ledger_source_ref.sql
A	backend/migrations/182_account_upstream_billing_rate_history.sql
A	backend/migrations/183_upstream_site_logo_cache.sql
A	backend/migrations/191_allow_async_usage_request_type.sql
A	backend/migrations/192_ops_wecom_alert_notification.sql
A	backend/migrations/194_ops_node_metrics.sql
A	backend/migrations/195_auth_cache_invalidation_broadcast.sql
A	backend/migrations/196_ops_system_metrics_source_node.sql
A	backend/migrations/197_oauth_refresh_leases.sql
A	backend/migrations/221_content_moderation_node_metrics.sql
M	backend/migrations/auth_identity_payment_migrations_regression_test.go
A	backend/migrations/oauth_refresh_leases_migration_test.go
M	deploy/.env.example
M	deploy/config.example.yaml
M	deploy/docker-compose.dev.yml
A	deploy/tests/multiregion/README.md
A	deploy/tests/multiregion/docker-compose.yml
A	deploy/tests/multiregion/nginx.conf
A	deploy/tests/multiregion/run.sh
M	docs/PAYMENT.md
M	docs/PAYMENT_CN.md
A	docs/UPSTREAM_0.1.179_HCAI_AUDIT_CN.md
A	docs/UPSTREAM_0.2.7_HCAI_MERGE_CN.md
M	docs/channel-monitor-v2-safe-defaults.md
M	frontend/.eslintignore
M	frontend/package.json
M	frontend/pnpm-lock.yaml
A	frontend/pnpm-workspace.yaml
A	frontend/public/hcai/assets/image-2-showcase-CRhrZOEM.png
A	frontend/public/hcai/hcai-logo.svg
A	frontend/public/hcai/logo.png
A	frontend/public/hcai/main.js
A	frontend/public/hcai/page.html
A	frontend/public/hcai/planets.js
A	frontend/public/hcai/style.css
A	frontend/public/hcai/three.core.min.js
A	frontend/public/hcai/three.module.min.js
M	frontend/src/api/__tests__/admin.accounts.upstreamBillingProbe.spec.ts
D	frontend/src/api/__tests__/admin.system.rollback.spec.ts
M	frontend/src/api/admin/accounts.ts
M	frontend/src/api/admin/affiliates.ts
M	frontend/src/api/admin/backup.ts
M	frontend/src/api/admin/ops.ts
M	frontend/src/api/admin/redeem.ts
M	frontend/src/api/admin/riskControl.ts
M	frontend/src/api/admin/settings.ts
M	frontend/src/api/admin/system.ts
M	frontend/src/api/modelPlaza.ts
A	frontend/src/assets/upstream-providers/new-api-legacy.png
A	frontend/src/assets/upstream-providers/new-api-modern.png
M	frontend/src/components/account/AccountUsageCell.vue
M	frontend/src/components/account/BulkEditAccountModal.vue
M	frontend/src/components/account/UpstreamBillingRateCell.vue
A	frontend/src/components/account/UpstreamBillingRateHistoryDialog.vue
M	frontend/src/components/account/__tests__/AccountUsageCell.spec.ts
M	frontend/src/components/account/__tests__/UpstreamBillingRateCell.spec.ts
A	frontend/src/components/account/__tests__/UpstreamBillingRateHistoryDialog.spec.ts
A	frontend/src/components/account/upstreamBillingRateHistoryCache.ts
M	frontend/src/components/admin/account/AccountBulkActionsBar.vue
M	frontend/src/components/admin/monitor/MonitorFormDialog.vue
M	frontend/src/components/admin/usage/UsageFilters.vue
M	frontend/src/components/admin/usage/UsageTable.vue
M	frontend/src/components/common/HelpTooltip.vue
M	frontend/src/components/common/Select.vue
M	frontend/src/components/common/VersionBadge.vue
M	frontend/src/components/common/__tests__/HelpTooltip.spec.ts
M	frontend/src/components/common/__tests__/Select.spec.ts
M	frontend/src/components/keys/UseKeyModal.vue
M	frontend/src/components/keys/__tests__/UseKeyModal.spec.ts
M	frontend/src/components/layout/AppHeader.vue
M	frontend/src/components/layout/AppLayout.vue
M	frontend/src/components/layout/AppSidebar.vue
A	frontend/src/components/layout/__tests__/AppHeaderModelPlaza.spec.ts
A	frontend/src/components/layout/__tests__/AppLayoutScrollContainer.spec.ts
M	frontend/src/components/layout/__tests__/AppSidebar.spec.ts
M	frontend/src/components/layout/__tests__/docUrlSanitization.spec.ts
M	frontend/src/components/layout/__tests__/siteLogoSanitization.spec.ts
M	frontend/src/components/modelPlaza/ModelPlazaContent.vue
M	frontend/src/components/modelPlaza/PlazaFilterBar.vue
M	frontend/src/components/modelPlaza/PlazaGroupSection.vue
M	frontend/src/components/modelPlaza/PlazaModelPricingTable.vue
M	frontend/src/components/modelPlaza/__tests__/PlazaGroupSection.spec.ts
M	frontend/src/components/modelPlaza/__tests__/PlazaModelPricingTable.spec.ts
M	frontend/src/components/payment/PaymentProviderDialog.vue
M	frontend/src/components/payment/__tests__/PaymentProviderDialog.spec.ts
M	frontend/src/components/user/profile/ProfileIdentityBindingsSection.vue
A	frontend/src/i18n/__tests__/staticLocaleKeys.spec.ts
M	frontend/src/i18n/locales/en/admin/accounts.ts
M	frontend/src/i18n/locales/en/admin/channels.ts
M	frontend/src/i18n/locales/en/admin/ops.ts
M	frontend/src/i18n/locales/en/admin/overview.ts
M	frontend/src/i18n/locales/en/admin/resources.ts
M	frontend/src/i18n/locales/en/admin/settings.ts
M	frontend/src/i18n/locales/en/common.ts
M	frontend/src/i18n/locales/en/dashboard.ts
M	frontend/src/i18n/locales/en/misc.ts
M	frontend/src/i18n/locales/zh/admin/accounts.ts
M	frontend/src/i18n/locales/zh/admin/channels.ts
M	frontend/src/i18n/locales/zh/admin/ops.ts
M	frontend/src/i18n/locales/zh/admin/overview.ts
M	frontend/src/i18n/locales/zh/admin/resources.ts
M	frontend/src/i18n/locales/zh/admin/settings.ts
M	frontend/src/i18n/locales/zh/common.ts
M	frontend/src/i18n/locales/zh/dashboard.ts
M	frontend/src/i18n/locales/zh/misc.ts
M	frontend/src/main.ts
M	frontend/src/types/index.ts
M	frontend/src/utils/__tests__/ccswitchImport.spec.ts
M	frontend/src/utils/__tests__/embedded-url.spec.ts
A	frontend/src/utils/__tests__/errorBadges.spec.ts
A	frontend/src/utils/__tests__/theme.spec.ts
A	frontend/src/utils/__tests__/usageRequestType.spec.ts
M	frontend/src/utils/ccswitchImport.ts
M	frontend/src/utils/embedded-url.ts
M	frontend/src/utils/errorBadges.ts
M	frontend/src/utils/pricing.ts
A	frontend/src/utils/theme.ts
M	frontend/src/utils/usageRequestType.ts
M	frontend/src/views/HomeView.vue
M	frontend/src/views/__tests__/HomeView.compact.spec.ts
A	frontend/src/views/__tests__/HomeViewDocLink.spec.ts
A	frontend/src/views/__tests__/HomeViewModelPlaza.spec.ts
M	frontend/src/views/admin/AccountsView.vue
M	frontend/src/views/admin/BackupView.vue
M	frontend/src/views/admin/RedeemView.vue
M	frontend/src/views/admin/RiskControlView.vue
M	frontend/src/views/admin/SettingsView.vue
M	frontend/src/views/admin/UsageView.vue
A	frontend/src/views/admin/__tests__/AccountsView.upstreamQuota.spec.ts
M	frontend/src/views/admin/__tests__/GroupsView.codexManifest.spec.ts
M	frontend/src/views/admin/__tests__/RedeemView.batchUpdate.spec.ts
M	frontend/src/views/admin/__tests__/RiskControlView.spec.ts
M	frontend/src/views/admin/__tests__/SettingsView.spec.ts
M	frontend/src/views/admin/affiliates/AdminAffiliateRecordsTable.vue
M	frontend/src/views/admin/ops/components/OpsAlertEventsCard.vue
M	frontend/src/views/admin/ops/components/OpsAlertRulesCard.vue
M	frontend/src/views/admin/ops/components/OpsDashboardHeader.vue
M	frontend/src/views/admin/ops/components/OpsEmailNotificationCard.vue
M	frontend/src/views/admin/ops/components/OpsErrorDetailModal.vue
M	frontend/src/views/admin/ops/components/OpsErrorLogTable.vue
M	frontend/src/views/admin/ops/components/OpsRuntimeSettingsCard.vue
M	frontend/src/views/admin/ops/components/OpsSettingsDialog.vue
M	frontend/src/views/admin/ops/components/__tests__/OpsErrorLogTable.spec.ts
M	frontend/src/views/admin/ops/types.ts
M	frontend/src/views/admin/settings/EmailTemplateEditor.vue
M	frontend/src/views/auth/OAuthCallbackView.vue
M	frontend/src/views/auth/__tests__/OAuthCallbackView.spec.ts
M	frontend/src/views/user/CustomPageView.vue
M	frontend/src/views/user/KeysView.vue
M	frontend/src/views/user/UsageView.vue
M	frontend/src/views/user/__tests__/CustomPageView.spec.ts
9345eab94 hcai(fix): repair backend dependency wiring after v0.2.7 merge
d6016cbaa docs(hcai): record v0.2.7 merge validation
e009765e9 test: fix repository test assignment
4e0ca430d test: fix upstream merge CI regressions
fbd800329 hcai(fix): limit channel pricing priority to plaza display
90b4dfe24 hcai(fix): prioritize channel model pricing
33bf9807a hcai(fix): restore model plaza pricing and locale coverage
10daaeb2d hcai(fix): prevent homepage flash during loading
a256f6e73 test: update admin settings contract fixture
efb70b1b2 fix: restore plugin setting persistence and hcai home
790474868 hcai(fix): persist plugin management setting (#6)
e633ed510 hcai(fix): persist plugin management setting
bae2faede hcai(release): set version 0.1.183-hcai
5eba5aa1e hcai(merge): sync upstream v0.1.183 and retain HCAI features (#5)
2dce129f5 hcai(ci): regenerate server wiring
a60f0b601 hcai(ci): fix upstream check failures
b1d588bc3 hcai(ci): fix pnpm 11 workspace overrides
a90686dd1 hcai(test): align home view assertions with upstream implementation
77cda5c0c hcai(merge): align upstream model plaza and home components
91d5fad7c hcai(fix): resolve v0.1.183 merge build issues
296f4335a hcai(ci): establish reliable PR checks and remote account search (#4)
935d1858d hcai(ci): build backend without missing frontend artifacts
04467ae85 hcai(test): make CI checks environment independent
faa5be431 hcai(fix): enable debounced remote monitor account search
d0f8ed7e8 hcai(chore): establish dev branch workflow and CI governance
3e5ab4779 hcai(fix): pass config to channel monitor quota fetcher
e041c600b hcai(docs): add v0.1.179 deployment audit
5a141e290 hcai(fix): gate CN provider checks across nodes
13890907f hcai(feat): 实现首页主题切换功能，添加主题切换按钮和相关样式，支持根据系统设置和用户选择保存主题偏好
1daf877e3 hcai(fix): 更新 Node.js 版本至 22
f1d1c7d92 hcai(version): set version to 0.1.176-hcai(fix)
4b04bfae3 Merge pull request #5668 from Wei-Shaw/fix/codex-turn-state-and-fingerprint-optin
153210494 Merge pull request #5641 from InCerryGit/fix/issue-5624-remote-compaction-v2
450e0e3c5 hcai(fix): 更新 HomeView 以支持公共文档链接和模型广场入口，添加相关单元测试
fbec96b03 hcai(feat): 增加内容审核节点状态管理功能，支持集群聚合和运行时快照
52cd37165 hcai(feat): enhance risk control view with additional moderation endpoints and key management features
658697f9f feat(hcai): 添加支付宝沙箱环境支持及相关配置更新
a07a6f9e2 fix(hcai): 修复一系列问题 - 修复兑换码返利基数计算错误，人民币销售价应按模型广场充值倍率换算为美元 - 修复企业微信通知去重键清理逻辑，按前缀定向删除，避免误删运行配置 - 修复自定义菜单外部链接构建逻辑，避免泄露用户凭证和来源上下文
2e07dad22 feat(frontend): filter API key groups by platform
ba26f42d4 hcai(multiregion):完善 OAuth 刷新租约、后台任务协调及多节点监控
c0b521b02 hcai(fix): harden multi-region task coordination and observability
5d4a2f52e hcai(fix): update OpenAI CC Switch model version to gpt-5.6-sol
a1501cd44 hcai(fix): Optimize the CC-Switch import usage query script to support four billing modes (Wei-Shaw#5074) Refactor the hardcoded `usageScript` within `executeCcsImport`: - Error handling: Detect `error` or `isValid === false` and return `invalidMessage`. - Subscription mode: Pass through `used`/`total`; display progress percentages for daily, weekly, and monthly windows in the `extra` field. - Quota-limited mode: Include `used`, `total`, and percentage. - Rate-limited mode: Display the window with the highest usage rate as the primary metric; list all windows in the `extra` field. - Balance mode: Include `used` (derived from `usage.total.cost`) and `total`. - Pass through `planName` to distinguish between the four modes. - Unlimited subscription: Set `remaining` to `null` and `extra` to "Unlimited" to avoid displaying negative values. - Improve compatibility by using `var`/`function` syntax and specifying `User-Agent` and `Content-Type` headers.
4bdde94a5 hcai(fix): update click handlers to stop event propagation and patch account data without reloading
df2e29909 hcai(refactor): remove rate filtering from PlazaFilterBar and ModelPlazaContent
6d0aeb489 hcai(version): update version format by removing 'v' prefix
25d6edd04 feat(hcai): add WeCom notification support for alert rules and events
09ee22219 hcai-feat(model-plaza): implement CNY to USD conversion for pricing and enhance UI
6dcf5e969 hcai-fix(service): update comments and logic for reasoning item ID handling
c84cf6a89 feat(hcai): record async image usage and errors
943b36c88 refactor(hcai): remove update and restart endpoints, streamline update logic, and clean up frontend components
94c9a02fd feat(hcai):Refactor update service tests and remove rollback functionality
f5ce99319 chore(hcai): update pnpm version to 11.10.0
1c1000bff fix: harden upstream identity invalidation and logo handling
e034b79ee feat: detect upstream identity and site logo
708d7779b test: fix billing history integration fixtures
ee670ca57 feat: add upstream billing rate history
9adc4089c fix: prevent upstream probe starvation
b9f8ffeab feat(admin): enrich upstream billing information
a35015cbf ui(hcai): strip /v1 from Anthropic Claude Code base URL in UseKeyModal
b333c26a5 ci(hcai): Add GitHub Actions workflow for building and releasing Linux AMD64 deployment package
c56c7cbed hcai: decode desktop OAuth redirect
31ccb2dbc hcai: add desktop OAuth callback fallback
ec6f66431 chore: sync VERSION to 0.1.156
5fcc9c3c7 hcai: support CC Switch OAuth callback bridge
c32c16c6c chore: sync VERSION to 0.1.155
90dd38945 HCAI: 更新首页模型展示与动态能力模块
b8b1d5049 chore: sync VERSION to 0.1.153
43fb72d8f HCAI: 更新首页模型展示与动态能力模块
f3470c59d chore: sync VERSION to 0.1.150
c5d6c63c3 chore: sync VERSION to 0.1.146
cfb17cb67 chore: sync VERSION to 0.1.145
63e1d1839 chore: sync VERSION to 0.1.144
ed11d1b37 chore: sync VERSION to 0.1.143
3f31b6ffc Update HCAI home pricing table
d3c656fb8 hcai: prevent grouped sidebar items from rendering as standalone links
08fdb9917 hcai: bump displayed version to 0.1.139
2e1e7521c hcai: add an option to open sidebar menu items in a new window.
8fa35fc52 hcai: add records of turnover-based rebates for redemption codes
7a0c2e022 hcai: add redeem code sale price rebate support and hcai frontend
```

## 2026-11-04 增量记录：Token 请求统计（未发布）

此节独立于历史差异快照；工作基线 `382bc8626`，本次没有重新生成全量基线。新增/修改范围为 Token stats repository/service/cache/test、admin handler 时间桶/test、OpsService Redis/singleflight 字段与 Wire 接线、运维高级设置默认值/test、前端 ops API/仪表盘/Token 卡与测试、中英文截至时间文案。没有改 usage_logs 索引、统计指标或生产数据。文档证据见 [排查与优化记录](Token请求统计高IO排查与优化-2026-11-04.md)、[本地计划](Token请求统计本地执行计划-2026-11-04.txt)、[生产只读检查](Token请求统计生产只读检查-2026-11-04.sql)。生产实际基线与共享 Redis 条件需上线前核实，不能以该工作区的旧 VERSION 直接覆盖 0.2.19。

### 2026-11-04 后续差异：Token 统计数据库缓存

在同一工作基线上替换首轮 Redis 实现：新增 `249_ops_token_stats_cache.sql`、repository 缓存/事务锁和跨连接池 PostgreSQL 集成测试；service 仅保留 key 与 singleflight，移除 Redis 字段及 provider/Wire 依赖改动。查询表达式和前端方案保持不变。新增 [数据库缓存实现记录](Token请求统计数据库缓存实现-2026-11-04.md)；不改写历史基线，未部署。

## 2026-11-11：0.2.21-hcai 基线追加

保留历史快照。新上游基线为v0.2.21 `10ba8f9b4dc2e6023d4a9879ab77b21841babd10`；对应[净差异清单](上游净差异清单-0.2.21-hcai.md)及[冲突记录](上游合并记录-0.2.21-hcai.md)。本轮另修复HCAI管理员返利来源关联查询，不更改资金写入行为；源码和集成测试为affiliate_repo相关三文件。

## 2026-11-14 待审核增量：设置缓存跨节点失效

此为本地未提交增量，不改写 0.2.21-hcai 已发布基线。新增 service/setting_invalidation.go 及 service、admin handler、web 定向测试；修改 setting_service.go、server/router.go、cmd/server/wire.go/wire_gen.go/wire_gen_test.go，以及 web/html_cache.go/embed_on.go。功能范围为复用现有 Redis 发布/订阅失效元数据、重连与周期补偿、应用清理和 HTML 代次保护，不包含全设置热缓存同步、数据库迁移或新接口。文档增量见[实现记录](系统设置多节点缓存失效修复-2026-11-14.md)，测试与已知限制见该记录；尚未提交发布或部署。

### 同日后续增量：四类运行时缓存

在前述本地设置总线基础上，修改setting_update.go/websearch_config.go同步只读运行时；新增service/cache_reconciliation.go及repository/cache_subscription.go，修改错误透传/TLS服务及缓存适配器、Wire生命周期。新增setting_runtime_sync_test.go和cache_reconciliation_test.go；历史基线不变，未提交/发布/部署。[实现与验证](四类运行时缓存多节点一致性修复-2026-11-14.md)。

## 2026-11-14 修订版本发布准备

按用户指定版本 `v0.2.21-hcai(fix1)` 整理本地多节点缓存修复并保留已发布 0.2.21 历史。另补充该括号版本的插件兼容规范化及回归，数字基础版本更新比较行为不变。发布状态、最终 CI 和产物证据见[修订发布记录](版本发布记录-0.2.21-hcai(fix1).md)。当前不包含生产部署。

## 2026-11-14 正式发布状态追加

本次系统设置及四类运行时缓存修复已包含于 [v0.2.21-hcai(fix1)](https://github.com/WangYa-Technology/sub2api/releases/tag/v0.2.21-hcai%28fix1%29)，发行源码 `2db175f8d4b79115e1010b1610391da025a9fdaa`。最终dev/main代码PR的Backend/Frontend及自动构建全部成功，归档、二进制、SHA256和工具链已核验；详见[修订发布记录](版本发布记录-0.2.21-hcai(fix1).md)。上文“本地待审核/未发布”为此前阶段的历史状态，不改写历史结论。本次未部署，不宣称生产验收完成或全部缓存即时强一致。

## 2026-11-28：0.2.26-hcai 新基线增量（pending）

本节新增记录，不改写历史全量快照。第一父为 `caa1a574ca1d328c966815d7100526936c56c28a`，固定上游 Release SHA 为 `9494105c7e350937a61bd78b3f913a5a10867f58`，目标版本为 `0.2.26-hcai`。该上游范围共有 689 个变更路径；按当前工作区与上游 blob 比较，非 docs HCAI 净差异为 452 个路径，其中 40 个与上游增量交叉；8 个文件发生文本冲突，已逐 hunk 合并。完整路径可由[净差异清单](上游净差异清单-0.2.26-hcai.md)中的两个 `git diff --name-status` 命令重现。

受影响的完整范围包括 backend Go 源码/测试、`backend/go.mod` 与 `go.sum`、前端 Vue/locale/测试、`frontend/pnpm-lock.yaml`、图片/内容审核、账户额度与代理计数、缓存/租约/节点运维、支付/兑换返利和上游协议桥接。相对上游，HCAI 专属首页资源、统一 CI/amd64 Release workflow、README 品牌入口、多节点自定义实现和下列完整迁移文件名继续保留：`154_add_redeem_code_sale_price.sql`、`155_affiliate_ledger_source_ref.sql`、`182_account_upstream_billing_rate_history.sql`、`183_upstream_site_logo_cache.sql`、`191_allow_async_usage_request_type.sql`、`192_ops_wecom_alert_notification.sql`、`194_ops_node_metrics.sql`、`195_auth_cache_invalidation_broadcast.sql`、`196_ops_system_metrics_source_node.sql`、`197_oauth_refresh_leases.sql`、`221_content_moderation_node_metrics.sql`、`249_ops_token_stats_cache.sql`。没有新增或改写已发布迁移。

完整 452 路径清单已按当前工作区 blob 生成并保存在[0.2.26 净差异清单](上游净差异清单-0.2.26-hcai.md#当前工作区相对固定上游的完整非-docs-路径452)；该生成清单与本节历史快照分离。

本版本增量差异和被上游吸收/保留的行为见[上游合并记录-0.2.26-hcai](上游合并记录-0.2.26-hcai.md)。静态冲突检查和版本解析已完成；运行时测试、完整构建、隔离环境验收、远程 CI、CODEOWNER、Release 和部署均未完成，不能把本节作为发布成功证据。

## 2026-12-02：0.2.27-hcai 新基线候选（pending）

第一父 `72eef7887df3bbeb505cd09531dc3a4e7bd6bfa6`、上游 v0.2.27 `4f41f253f4422753ce7ba16f7ad7ab5d0bdf05e5`、共同祖先 `9494105c7e350937a61bd78b3f913a5a10867f58`。上游增量 179 路径，交叉 39 路径；本工作区相对上游完整非 docs 净差异 456 路径，相对第一父 177 路径，包含测试、生成文件、锁文件及有意删除文件。完整双向清单/12 个 HCAI 完整迁移名见[本版净差异](上游净差异清单-0.2.27-hcai.md)，新文档另列，不混入旧计数。

8 个冲突文件（11 个文本 hunk + 1 modify/delete）逐项合并，未整文件 ours/theirs。旧 HCAI 非 docs 差异没有整文件归零；HCAI 首页/插件/价格优先级/凭据隔离/支付返利/图片 MinIO/多节点/发行差异保留。新交叉适配为内容审核 target 预编译及健康隔离、端点感知放行缓存、cluster worker Stop 和三项回归。上游 release-tools VERSION 门控保留为 helper，上游发行 workflow 继续删除；README 保留 HCAI 且更新源码版本。

317 个 HCAI SQL 与 305 个上游 SQL 均原样保留，无新增迁移。Wire 源和生成、前端 lock/workspace 不变，x/image 更新且保留 MinIO。逐项审查/失败和未运行验证见[合并记录](上游合并记录-0.2.27-hcai.md)、[部署前审查](部署前审查-0.2.27-hcai.md)。本节仅候选工作区证据，CI/正式 Release/部署未发生；以前历史快照和提交附录不改写。
