# Changelog

每个版本一节，标题是 `## <版本>`。这一节就是应用内更新窗口里的「更新说明」，先写中文、再写英文。用编号列表，不用 `-`：更新窗口会把无序列表画成圆点。

## 0.11.0

中文

1. 新增匿名使用统计，默认开启，可在“设置 › 通用 › 隐私”关闭
2. 每个使用日最多发送一次随机安装 ID、应用版本和日期，记录保留 90 天
3. 关闭统计会删除本机安装 ID，重启或升级后仍保持关闭

English

1. Anonymous usage statistics are on by default and can be turned off in Settings › General › Privacy
2. Only a random installation ID, app version and date are sent at most once per active day, and records are kept for 90 days
3. Turning off sharing deletes the local installation ID and keeps sharing off across restarts and updates

## 0.10.1

中文

1. 应用已通过 Apple 签名和公证，下载后双击即可打开，不用再手动放行

English

1. Skill Stow is now signed and notarized by Apple, so a downloaded copy opens with a double-click, no manual approval needed

## 0.10.0

中文

1. 只放在一个 Agent 文件夹里的 Skill，现在可以点“收进 Skill 库”统一维护

English

1. A skill kept in just one Agent's folder can now be moved into the Skill Library with Move to Library and maintained in one place

## 0.9.0

中文

1. 新增俄语界面，可在语言设置里切换，日期按俄语习惯显示
2. 使用情况页里“次”“天”等单位会跟着数字变化，各语言的单复数都读得通顺
3. 外观主题的“跟随系统”文字与语言选择分开，各语言的翻译互不影响

English

1. Russian is now available as an interface language in the language settings, with dates shown in Russian order
2. Units on the usage page such as calls and days now match the number shown, so plurals read correctly in every language
3. The theme setting's follow-system option now has its own wording, separate from the language picker

## 0.8.0

中文

1. 界面新增日语，可以在设置的语言里选择，系统语言是日语时也会自动显示日语

English

1. The interface now supports Japanese, chosen in Language settings or used automatically when the system is set to Japanese

## 0.7.2

中文

1. Cline、Kimi、Windsurf 等十几个 Agent 能读到哪些 Skill，显示得更准确了
2. Pi、Cline 等自己能停用单个 Skill 的 Agent，现在显示“在 Agent 中设置”
3. 在项目里只给 Cline 或 Continue 添加 Skill 时，会放进它自己的目录
4. 只装 Antigravity App 或 IDE 时，也能添加 Gemini CLI 的 Skill
5. 给 Kimi 添加 Skill 时，会放进它真正读取的目录

English

1. Skill Stow now shows more accurately which skills Cline, Kimi, Windsurf and a dozen other agents can actually read
2. Agents such as Pi and Cline that can turn off a single skill themselves now show Set in Agent
3. Adding a project skill for only Cline or Continue now puts it in that agent's own folder
4. With only the Antigravity App or IDE installed, you can now add Gemini CLI skills
5. Skills added for Kimi now go into the folder it actually reads

## 0.7.1

中文

1. 没拖进「应用程序」就直接打开的应用，更新时会提示先移到「应用程序」再更新

English

1. If you open the app without moving it to Applications first, it now tells you to move it there before it can update

## 0.7.0

中文

1. 打开应用时会回到上次停留的页面，不再每次都从同一页开始
2. 技能市场里的技能可以直接拖到其他应用或复制链接，右键还能在 GitHub 或网页上打开
3. 技能市场的搜索框可以看到最近搜过的 10 次搜索，点一下就能再搜
4. 在技能市场按 Esc 会先关闭右侧的详情，再按一次才清空搜索

English

1. The app reopens on the page you were on last time instead of always starting on the same one
2. Market skills can be dragged into other apps or copied as a link, and the right-click menu opens them on GitHub or the web
3. The Skill Market search box lists your last 10 searches, so you can run one again with a click
4. Pressing Esc in the Skill Market now closes the detail pane first, and clears the search on the next press

## 0.6.0

中文

1. 可以看到 Codex 插件里自带的 Skill 了
2. 可以直接在应用里卸载 Claude Code、WorkBuddy 和 Codex 安装的插件
3. Codex 自带的 Skill 删不掉，但可以在详情里停用
4. 卸载插件时不再被后台扫描打断，完成后列表自动刷新
5. WorkBuddy 预装的插件按内置处理，不再提供卸载

English

1. You can now see the skills that come with Codex plugins in your library.
2. You can now uninstall plugins you installed for Claude Code, WorkBuddy, and Codex, right from the app.
3. Codex's built-in skills can't be deleted, but you can now disable them in their details.
4. Background scans no longer interrupt a plugin uninstall, and the list refreshes once it finishes.
5. WorkBuddy's preinstalled plugins are now treated as built-in and can't be uninstalled.

## 0.5.0

中文

1. feat(import): read GitHub-backed ClawHub skills from their GitHub repository
2. feat(update): show a dot on the settings gear when an app update is found
3. feat(market): show ClawHub author avatars
4. feat(market): add marketsnap to build market-extras.json
5. feat(market): add the cloud market page
6. feat(import): read ClawHub links in the add page
7. feat(market): fetch and cache skills.sh and ClawHub listings
8. feat(import): add ClawHub as an import source
9. fix(i18n): use the word Skill throughout the Chinese UI
10. fix(i18n): rename the market and skill updates pages in Chinese
11. fix(update): drop the hint under the automatic app update switch
12. fix(sidebar): leave more room between the toolbar and the first item
13. fix(market): use an upload icon for importing from the computer
14. fix(market): restyle filter chips and list skills in one column
15. fix(market): make search box span toolbar width and focus snapshots
16. fix(market): fix dark mode fallback icon contrast and search group keys

English

1. feat(import): read GitHub-backed ClawHub skills from their GitHub repository
2. feat(update): show a dot on the settings gear when an app update is found
3. feat(market): show ClawHub author avatars
4. feat(market): add marketsnap to build market-extras.json
5. feat(market): add the cloud market page
6. feat(import): read ClawHub links in the add page
7. feat(market): fetch and cache skills.sh and ClawHub listings
8. feat(import): add ClawHub as an import source
9. fix(i18n): use the word Skill throughout the Chinese UI
10. fix(i18n): rename the market and skill updates pages in Chinese
11. fix(update): drop the hint under the automatic app update switch
12. fix(sidebar): leave more room between the toolbar and the first item
13. fix(market): use an upload icon for importing from the computer
14. fix(market): restyle filter chips and list skills in one column
15. fix(market): make search box span toolbar width and focus snapshots
16. fix(market): fix dark mode fallback icon contrast and search group keys

## 0.4.0

中文

1. feat(browse): follow relative Markdown links in the reader
2. feat(delete): list the paths a deletion touches in the confirm dialog

English

1. feat(browse): follow relative Markdown links in the reader
2. feat(delete): list the paths a deletion touches in the confirm dialog

## 0.3.1

中文

1. fix(library): show hidden skill files and allow jumping to security evidence

English

1. fix(library): show hidden skill files and allow jumping to security evidence

## 0.3.0

中文

1. feat(browse): list uncommitted project skills in the toolbar
2. feat(library): read git state of project skills

English

1. feat(browse): list uncommitted project skills in the toolbar
2. feat(library): read git state of project skills

## 0.2.0

中文

1. 应用可以自己更新了：菜单「检查应用更新…」或「设置 › 通用 › 应用更新」里检查、下载并安装新版本，之后的版本能只下载变化的部分。
2. 自动检查更新默认关闭，打开后每次启动和之后每天检查一次。
3. 英文界面下，技能卡片底部的标记不再被截断。

English

1. Skill Stow now updates itself: check, download and install new versions from Check for App Updates… or Settings › General › App Updates. Later versions download only what changed when they can.
2. Automatic update checks are off by default. When on, the app checks at each launch and once a day after that.
3. In the English interface, the flags at the bottom of skill cards are no longer cut off.
