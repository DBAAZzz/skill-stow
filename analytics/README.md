# Skill Stow 活跃安装统计

独立的 Cloudflare Worker 和 D1 数据库。官网 Worker 继续只提供静态资源。首次安装或升级时，若未保存统计偏好，统计默认开启。可随时在「设置 › 通用 › 隐私」关闭。开发版和正式版使用同一份本机偏好，示例模式永不上报。

## 看统计

在本目录使用有 D1 读取权限的 Cloudflare 账号执行以下命令，也可以在 D1 控制台逐条运行 [report.sql](report.sql)。服务没有公开查询接口。

```sh
npx wrangler d1 execute DB --remote --command="$(cat report.sql)"
```

1. 今日、近 7 天和近 30 天的活跃安装数，包含尚未结束的 UTC 当天。
2. 近 30 天逐日活跃安装数，零活动日省略。
3. 近 30 天各版本活跃安装数，每个安装按最近一次观测的版本计入一次。
4. 次日、第 7 天和第 30 天留存率。每个周期取最近 30 个已可完整观察的首次活跃日，按安装数加权。分母是这些日期首次出现的安装数，分子是其中在指定第 N 天再次活跃的数量。比如第 7 天留存使用 37 天前到 8 天前首次出现的安装。没有符合条件的安装时返回 NULL。

这里的「首次」指上报时过去 89 个 UTC 日没有该 ID 的记录。首日标记随记录写入，早期记录过期不会让持续活跃的安装再次算作新增。关闭再开启、清空应用数据和不同 Mac 会产生不同 ID。未参与、离线或请求失败会导致漏计。接口公开且无账号认证，可能收到模拟请求。结果只适合看趋势，无法还原总用户数或安装前的历史。

## 数据流

首次上报或手动切换开关时在应用数据目录创建仅本用户可读写的 `analytics.json`，保存 128 位随机 ID 和上次尝试日期。每个 UTC 日在开启、启动或回到前台时最多尝试一次。请求超时 5 秒，不跟随重定向，当天不重试。关闭后停止发送，文件只保留关闭标记，删除安装 ID 和日期。重启和升级会保留关闭状态。偏好文件损坏时暂停发送，删除文件则恢复默认值。用户关闭统计后，已经送达的数据按原计划过期。

`POST https://stats.skillstow.xyz/v1/activity` 仅接受当天日期、32 位小写十六进制 ID 和三段式版本号。请求体最多 256 字节。Worker 用来源 IP 限流，不记录请求日志，不把 IP 或原始 ID 存入 D1。D1 保存 ID 的 SHA-256 摘要、UTC 日期、版本和首次出现标记，按摘要与日期去重。首次收到有效上报时，独立的 Durable Object 设置每日 00:05 UTC 的清理闹钟，删除超出最近 90 个 UTC 日的明细。清理失败时 15 分钟后重试。闹钟不接收安装数据。摘要能关联同一安装多天的活动。

## 本地验证

使用 Node.js 24 或更新版本和 Wrangler 4。在本目录执行，以下命令只使用本地数据。

```sh
node --test worker.test.mjs
npx wrangler d1 migrations apply DB --local
npx wrangler d1 execute DB --local --file report.sql
npx wrangler deploy --dry-run
npx wrangler dev --local
```

## 部署与维护

生产数据库 `skill-stow-analytics` 已绑定到 `wrangler.jsonc` 中的 `DB`。在管理 skillstow.xyz 的 Cloudflare 账户中先执行迁移，再部署 Worker。数据库 ID 是资源标识，账户令牌不能提交。

```sh
npx wrangler d1 migrations apply DB --remote
npx wrangler deploy
npx wrangler d1 execute DB --remote --command="$(cat report.sql)"
```

Worker 的自定义域名、限流和定时清理都在 wrangler.jsonc 中配置。其他部署请自行创建 D1，替换数据库 ID、自定义域名和客户端的 `activityURL`。官网的自动部署流程不会更新此服务。
