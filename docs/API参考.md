# Bee Go SDK API 参考

## 调用方式

每个消息或事件回调都应使用本次回调的机器人上下文创建 SDK：

```go
bee, err := NewBeeAPI(robotJSON)
if err != nil {
    return MessageContinue
}

_, _ = bee.Friend(friendID).SendText("你好哦")
_, _ = bee.Group(groupID).SendText("大家好")
_, _ = bee.Channel(channelID).SendImage("图片", imageURL)
_, _ = bee.ChannelDM(guildID).SendText("频道私信")
```

`BeeAPI` 保存当前回调的原始机器人上下文，并解析其中的 `plugin_id`、`msg_id` 和 `event_id`。易语言参数「机器人」对应整段 `robotJSON`，由 SDK 内部保存和使用。参数「机器人ID」对应机器人的标识。消息级操作使用本次回调创建的 `BeeAPI`。

## 群消息私聊回复

在 `onGroupMessage` 中，发送者与机器人为好友时，可以用本次回调的 `robotJSON` 创建 `BeeAPI`，以发送者的 `userID` 为目标发送好友消息。

```go
_, _ = bee.Friend(userID).SendText("收到")
```

`SendText` 使用本次群消息上下文中的 `msg_id` 和 `event_id` 进行被动回复。直接调用 `RobotContext.SendFriendMessage`（52 号 API）时，将 `friendID` 设为发送者的 `userID`，并将 `active` 设为 `false`。

## 初始化协议

Go SDK 提供与易语言 SDK 初始化段对齐的类型和函数：

```go
info := PluginInfo{
    Name:        "测试插件",
    Author:      "周星星",
    Version:     "1.0",
    Description: "这是一个测试插件\n欢迎使用",
}

metadataJSON, err := InitializeBeePlugin(robotJSON, info)
```

`PluginInfo` 序列化为 Bee 需要的 `name`、`author`、`ver`、`text` JSON 字段。`InitializeBeePlugin` 会解析初始化机器人 JSON 中的 `api` 和 `plugin_id`。首次调用返回元数据 JSON，后续调用返回空字符串。模板的 `Bee_初始化` 返回值由构建工具根据 `plugin_main.go` 常量生成。C 壳会把初始化上下文传给每个新启动的 Worker，供 SDK 在回调缺少插件 ID 时使用。

## 插件应用数据目录

使用 SDK 获取当前插件专属的数据目录：

```go
dataDir, err := bee.GetAppDataDir()
if err != nil {
    return
}

configFile := filepath.Join(dataDir, "config.json")
```

生产环境返回：

```text
Bee框架根目录\plugin_data\插件名称
```

该方法根据 Worker 可执行文件所在目录计算，不依赖可能发生变化的当前工作目录。插件配置、数据库、缓存和文件日志都应写入此目录，不要写到 `plugin`、`temp_plugin` 或 DLL 所在目录。

## 协议规则

- 分隔符：`%@#bee#@%`
- 操作码 31、45、48 不携带 `plugin_id`。其余操作码优先使用当前回调的插件 ID，缺少时使用 Bee 初始化收到的插件 ID。
- 操作码 1～3、25～28、33～36、38～39、41～47、52～58、60、65～97 和 103～111 的命令带末尾分隔符。使用 `RobotContext.Call` 时只传实际参数，SDK 会自动追加末尾分隔符。之前用于补分隔符的额外空字符串应移除，实际为空的参数仍保留。
- 机器人 JSON 中的 `api` 字段兼容字符串和数字两种形态。
- 103、104、106 的第三个字段是当前回调的原始 `robotJSON`。对应的 Go 方法无需参数，并保留原文的字段、空白和转义。
- 77、84、85、107 和 109 的逻辑参数在线上格式中使用 `真` 或 `假`。8、11～13、17～20 只将 `1` 判为真。79、80、82、103 和 108 的逻辑返回值还接受 `真` 和包含 `on` 的文本（忽略大小写）。
- 主动消息清空 `msg_id` 和 `event_id`。
- 参数中不能包含协议分隔符。
- C 壳在 Bee 进程内调用 `robot.api`；Go worker 不直接使用函数地址。
- Bee 入站 GBK 参数由 C 壳 Base64 封装，worker 解码为 UTF-8。
- SDK 将 GBK 无法表示的字符编码为 UTF-16 `\uXXXX`，再由 C 壳将出站命令转为 GBK。
- 再次发送 Bee 返回的文本时，原样保留其中已有的 `\uXXXX`，例如 `\uD83D\uDE04你好`。Bee 会在处理消息时解析这些序列，手动反转义或增加反斜杠可能导致乱码。 [转发框架文本](AI开发指南.md#转发框架文本)

## Markdown 辅助函数

```go
at, _ := bee.At("user-openid")
everyone, _ := bee.AtEveryone()
input, _ := bee.InlineCommandInputText("帮助", "/help")
send, _ := bee.InlineCommand("发送", "/send")
mentionedID, _ := bee.MentionedUserID(message)
imageCode, _ := bee.TextImage("https://example.test/a.png")
```

`InlineCommandInputText` 在用户点击后把指令填入聊天框。`InlineCommand` 在点击后直接发送文字。`MentionedUserID` 调用 102 获取被艾特人 ID。`ParseMention` 用 31 取得机器人 ID、用 98 生成机器人的艾特码，再在收到的消息中查找并移除该艾特码。`TextImage` 调用 105 生成图片文本代码。

## 踢出群成员

`BeeAPI` 和 `RobotContext` 均提供 `KickGroupMembers(groupID, userIDs string, blockUser bool) (string, error)`，对应 107 号 API：

```go
result, err := bee.KickGroupMembers(groupID, "user-1#user-2", false)
if err != nil {
    // IPC 调用失败。
    return
}
if result != "" {
    // 处理框架返回的结果文本。
}
```

`userIDs` 支持单个成员 ID 或用 `#` 分隔的多个 ID，单次最多 20 个。`blockUser` 传 `false` 对应易语言的默认值；传 `true` 表示不再接收这些成员的加群申请。成功返回空文本，框架结果文本及 IPC 错误分别通过两个返回值原样传递。

## 好友基本信息

`BeeAPI` 和 `RobotContext` 均提供 `GetUserBasicInfo(userID string) (UserBasicInfo, error)`，对应 108 号 API。返回的 `UserBasicInfo` 包含昵称 `Nickname`、头像地址 `AvatarURL`、是否接收主动推送 `ReceivePush` 和跨应用用户标识 `UnionOpenID`。框架返回空数据或字段不足时，方法返回错误。

## 发送 Markdown Ex

`BeeAPI` 和 `RobotContext` 均提供以下方法。传入 Markdown 内容和可选的按钮 `keyboard` JSON，`keyboardJSON` 传 `""` 时不携带按钮。

好友和群 Markdown 优先使用 `SendFriendMarkdownEx` 和 `SendGroupMarkdownEx`，无按钮时也适用。频道 Markdown 按场景选择 `SendChannelMarkdown` 或 `SendChannelMarkdownEx`。

在 `content` 中用 `![#宽px #高px](图片地址)` 指定图片的显示宽高。宽在前、高在后，中间用一个空格分隔，单位为 `px`。调用 `RobotContext` 的 `SendFriendMarkdown`、`SendGroupMarkdown` 或 `SendChannelMarkdown` 时，同样可在 `MarkdownMessage.Native` 中使用此语法。

自定义键盘可用 `BuildKeyboard` 生成，返回的 JSON 可直接传给 `keyboardJSON`。 [Markdown 按钮 JSON](#markdown-按钮-json)

```go
content := "![#320px #180px](" + imageURL + ")"
friendResult, err := bee.SendFriendMarkdownEx(friendID, content, keyboardJSON, false, false)
groupResult, err := bee.SendGroupMarkdownEx(groupID, content, "", false)
channelResult, err := bee.SendChannelMarkdownEx(channelID, content, "", true)
```

最后一个参数用于控制群或频道消息是否主动发送。好友接口末尾依次为 `active` 和 `recallInteraction`，分别控制主动发送与互动召回。`active` 为 `false` 时使用当前回调的 `msg_id` 和 `event_id`，为 `true` 时清空这两个字段。频道的被动发送需要相应权限。

三个发送方法均返回框架的原始文本。发送成功时该文本为消息 ID，发送失败时为原因。IPC 调用失败通过 `error` 返回。

例如，群 Markdown Ex 成功后可返回 `ROBOT1.0_…!!`，其中 `…` 代表省略的 ID 内容。使用消息 ID 时应原样保留，包括末尾的 `!!`。`err == nil` 只表示 IPC 调用正常，返回文本非空时也可能是失败原因。只有框架明确返回权限错误时，才提示检查权限。

遇到 IPC 错误或无法识别的回执时，记录调用结果并按投递状态未确认处理，避免直接重发。确认框架明确拒绝本次发送后，才考虑换接口或降级。

## Markdown 按钮 JSON

`BuildKeyboard(botAppID, rows)` 接收 `[][]Button`，将按钮放在 `content.rows[].buttons[]`。机器人 AppID 可选。传 `""` 时省略 `content.bot_appid`，传入非空 AppID 时输出 JSON 字符串。框架也接受该字段为 JSON 数字。生成的 JSON 可传给 `Send*MarkdownEx` 的 `keyboardJSON`，也可填入 `MarkdownMessage.KeyboardJSON`。

```go
keyboardJSON, err := BuildKeyboard("", [][]Button{{
    {
        ID:         "approve",
        GroupID:    "review",
        Label:      "通过",
        Style:      4,
        Type:       1,
        Permission: 2,
        Data:       "approve",
        Modal:      &ButtonModal{Content: "确认通过？"},
    },
    {
        ID:         "reject",
        GroupID:    "review",
        Label:      "驳回",
        Style:      3,
        Type:       1,
        Permission: 2,
        Data:       "reject",
        Modal:      &ButtonModal{Content: "确认驳回？", ConfirmText: "驳回", CancelText: "返回"},
    },
}})
```

`ID` 留空时，`BuildKeyboard` 按从 0 开始的行号和列号生成按钮 ID，例如 `0_0`。同一键盘内出现重复按钮 ID 时返回错误。`Label` 和 `VisitedLabel` 留空时都使用 `按钮`，`Data` 留空时使用 `你好`。`Enter` 默认写入 `false`。

下面的字段均可省略。回调和指令按钮需要提供 `action.data`。 [QQ 机器人键盘字段定义](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages.post.html#schema-button)

### Button

| JSON 字段 | 类型 | 说明 |
|---|---|---|
| `id` | `string` | 按钮 ID，在同一键盘内唯一。 |
| `render_data` | `RenderData` | 按钮的文字和样式。 |
| `action` | `Action` | 点击按钮时执行的动作。 |
| `group_id` | `string` | 仅对 `action.type = 1` 的回调按钮生效。操作一个按钮后，同组其余按钮变灰并禁用。 |

### RenderData

| JSON 字段 | 类型 | 说明 |
|---|---|---|
| `label` | `string` | 按钮文字，最多 10 个字符。 |
| `visited_label` | `string` | 点击后显示的文字。省略时保持原按钮文字。 |
| `style` | `integer` | `0` 为灰色线框，`1` 为蓝色线框，`3` 为白底红字，`4` 为蓝底白字。 |

### Action

| JSON 字段 | 类型 | 说明 |
|---|---|---|
| `type` | `integer` | `0` 跳转网页或小程序，`1` 回调后台并传递 `data`，`2` 将 `@bot data` 填入输入框。 |
| `permission` | `Permission` | 点击按钮所需的权限。 |
| `data` | `string` | `type` 为 `1` 或 `2` 时必填，分别为回调数据或指令内容。 |
| `click_limit` | `integer` | 已废弃。原义为点击次数上限，`0` 表示不限次数。 |
| `unsupport_tips` | `string` | 客户端版本过低时显示的提示。 |
| `enter` | `boolean` | 单聊中的指令按钮可用。设为 `true` 时点击即发送 `data`，默认 `false`。从版本 `8983` 起支持。 |
| `reply` | `boolean` | 指令按钮可用。设为 `true` 时指令带上对这条消息的引用，默认 `false`。从版本 `8983` 起支持。 |
| `anchor` | `integer` | 仅适用于指令按钮，设置后忽略 `enter`。在版本 `8983` 及以上的手机 QQ 单聊中，`1` 唤起选图器。其他值暂无效果，桌面端不支持。 |
| `modal` | `Modal` | 点击后显示的二次确认弹窗，对应 `Button.Modal`。 |

### Permission

| JSON 字段 | 类型 | 说明 |
|---|---|---|
| `type` | `integer` | `0` 为指定用户，`1` 为管理员，`2` 为所有人。 |
| `specify_user_ids` | `[]string` | 有权限的用户 ID 列表。 |
| `specify_role_ids` | `[]string` | 有权限的身份组 ID 列表，仅在频道可用。 |

### Modal

| JSON 字段 | 类型 | 说明 |
|---|---|---|
| `content` | `string` | 非空时触发二次确认。提示最多 40 个字符，且不能包含 URL。 |
| `confirm_text` | `string` | 确认按钮文字，最多 4 个字符。留空时使用“确认”。 |
| `cancel_text` | `string` | 取消按钮文字，最多 4 个字符。留空时使用“取消”。 |

## 按钮发送与回调示例

在 `onGroupMessage` 中，用用户原消息 A 的 `robotJSON` 创建 `BeeAPI`，将回调的 `messageID` 传给 `sendRefreshButton`。示例使用标准库 `errors` 和 `strings`。`Permission: 0` 和 `UserIDs` 限制可点击的用户，`Data` 携带动作和 A 的消息 ID。发送带按钮的消息 B 时，`active` 传 `false`，使用 A 的回调上下文。用 `Type: 2` 填入聊天指令时，由普通消息回调接收用户实际发出的指令。

```go
const refreshButtonPrefix = "demo:refresh:"

func sendRefreshButton(bee *BeeAPI, groupID, userID, messageID string) (string, error) {
    if messageID == "" {
        return "", errors.New("缺少用户原消息 ID")
    }
    keyboard, err := BuildKeyboard("", [][]Button{{
        {
            ID:         "refresh",
            Label:      "刷新",
            Style:      1,
            Type:       1,
            Permission: 0,
            UserIDs:    []string{userID},
            Data:       refreshButtonPrefix + messageID,
        },
    }})
    if err != nil {
        return "", err
    }
    return bee.SendGroupMarkdownEx(groupID, "# 当前状态", keyboard, false)
}
```

调用方先处理 `err`，再按发送回执规则处理返回文本。成功回执中的消息 ID 属于卡片 B。 [发送回执规则](#发送-markdown-ex)

1. `Type: 1` 的点击走 `INTERACTION_CREATE`。群和好友在 `onCommonEvent` 处理，频道在 `onChannelEvent` 处理。用当前事件的 `robotJSON` 创建新的 `BeeAPI`。 [QQ 按钮回调协议](https://github.com/tencent-connect/bot-docs/blob/main/docs/develop/api-v2/server-inter/message/trans/msg-btn.md)
2. 根据实际载荷读取 `button_data`，例如 `data.resolved.button_data`，或带网关外层时的 `d.data.resolved.button_data`。Bee 也可能传入已解包的按钮数据。识别 `demo:refresh:` 前缀，取出前缀后的完整原消息 ID，并核对发卡时绑定的群和用户。有副作用的动作可用带有效期的一次性标识绑定群、用户和动作，在执行业务前防重复。
3. Bee 的部分群回调会采用文本包装，例如 `用户ID触发按钮回调在群群ID中，类型：group，按钮事件ID：event-id，回调数据JSON：{"button_data":"demo:refresh:original-message-id"}`。兼容这种回调时，先识别完整外层，再解析内层 JSON。来源参数和外层文本同时提供群或用户 ID 时，核对两者一致。应答使用本次点击的事件 ID，卡片消息 ID 用于引用或撤回。
4. 识别并校验本插件的按钮后及时应答。`0` 表示确认本次点击。在当前上下文有点击事件 ID 时用 `bee.RespondButton(0)`，从外层文本取得点击 ID 时显式传给 `bee.ctx.RespondButton(eventID, 0)`。应答返回的文本用于检查框架结果，后续聊天回复另行发送。 [QQ 交互应答协议](https://github.com/tencent-connect/bot-docs/blob/main/docs/develop/api-v2/server-inter/message/trans/msg-btn.md)

```go
// eventID 是从已验证的 Bee 群回调外层提取的点击事件 ID，普通回调传空字符串。
func acknowledgeRefreshButton(bee *BeeAPI, eventID string) (string, error) {
    if eventID != "" {
        return bee.ctx.RespondButton(eventID, 0)
    }
    return bee.RespondButton(0)
}
```

应答点击后，可用 `button_data` 里的 A 消息 ID 被动发送聊天回复。下面的 `bee` 来自本次点击回调，`groupID` 和 `buttonData` 已按上述步骤校验。复制上下文后只在副本设置发送用的 ID。

```go
func replyAfterRefreshClick(bee *BeeAPI, groupID, buttonData string) (string, error) {
    originalMessageID, ok := strings.CutPrefix(buttonData, refreshButtonPrefix)
    if !ok || originalMessageID == "" {
        return "", errors.New("刷新按钮数据缺少有效的原消息 ID")
    }

    replyContext := *bee.ctx
    replyContext.MessageID = originalMessageID
    replyContext.EventID = ""
    return replyContext.SendGroupMessage(groupID, "已刷新", "", false, false)
}
```

`SendGroupMessage` 的最后一个参数是 `active`。传 `false` 时使用 `replyContext.MessageID` 作为被动发送的 `msg_id`。好友和频道可用相同的上下文副本，分别调用 `SendFriendMessage` 和 `SendChannelMessage`，并将各自的 `active` 参数设为 `false`。

### 连续按钮回调示例

在 `onGroupMessage` 收到「我的庄园」（A）后，用 A 的上下文发送卡片 B。B 上的「查看田地」按钮使用 `Type: 1`，并将 `Data` 设为 `"manor:fields:" + messageID`，随动作带上 A 的消息 ID。每次点击都按前面的步骤校验 `button_data`、会话和点击者，再用本次事件创建的 `BeeAPI` 处理。

| 步骤 | 发送内容 | 被动发送的 `msg_id` | 被动发送的 `event_id` |
| --- | --- | --- | --- |
| 收到原消息 A | 卡片 B「查看田地」 | A 的消息 ID | 沿用 A 回调中的值 |
| 用户点击卡片 B | 卡片 C「返回庄园」，按钮 `Data` 为 `manor:menu` | `""` | B 上本次点击的事件 ID |
| 用户点击卡片 C | 新的庄园菜单卡片，「查看田地」按钮 `Data` 为 `manor:fields` | `""` | C 上本次点击的事件 ID |

每轮先确认本次点击。普通回调用 `bee.EventID()` 取得点击 ID，Bee 文本包装则使用已校验的外层点击 ID。用这个 ID 调用 `bee.ctx.RespondButton(eventID, 0)`，检查应答结果后，用同一个 ID 调用下面的发卡函数。`keyboardJSON` 由 `BuildKeyboard` 根据下一张卡片的按钮生成。

```go
func sendNextButtonCard(bee *BeeAPI, groupID, eventID, content, keyboardJSON string) (string, error) {
    if eventID == "" {
        return "", errors.New("缺少本次按钮点击的事件 ID")
    }

    replyContext := *bee.ctx
    replyContext.MessageID = ""
    replyContext.EventID = eventID
    return replyContext.SendGroupMarkdownEx(groupID, content, keyboardJSON, false)
}
```

`active=false` 会把副本中的空 `MessageID` 和本次点击的 `EventID` 传给框架。后续点击重复同样的流程，每次重新取得点击 ID。首个按钮携带 A 的 ID，后续按钮的 `Data` 只需携带下一步动作。卡片消息 ID 用于定位对应卡片。

## 1～111 操作码

| 操作码 | Go 常量 | 功能 |
|---:|---|---|
| 1 | `OpLog` | 输出日志 |
| 2 | `OpSendChannelMessage` | 发送子频道消息，成功返回消息 ID 文本 |
| 3 | `OpSendChannelDM` | 发送频道私信 |
| 4 | `OpListGuilds` | 返回框架的频道列表文本 |
| 5 | `OpGetGuild` | 取频道详细信息 |
| 6 | `OpListChannels` | 取子频道列表 |
| 7 | `OpGetChannel` | 取子频道详细信息 |
| 8 | `OpCreateChannel` | 创建子频道 |
| 9 | `OpGetChannelOnlineCount` | 取子频道在线人数 |
| 10 | `OpGetGuildMember` | 取频道成员详细 |
| 11 | `OpUpdateChannel` | 修改子频道 |
| 12 | `OpDeleteChannel` | 删除子频道 |
| 13 | `OpDeleteGuildMember` | 删除频道成员 |
| 14 | `OpListGuildRoles` | 取频道身份组列表 |
| 15 | `OpCreateGuildRole` | 创建频道身份组 |
| 16 | `OpUpdateGuildRole` | 修改频道身份组 |
| 17 | `OpIsGuildOwner` | 取是否频道主 |
| 18 | `OpIsGuildAdmin` | 取是否频道管理员 |
| 19 | `OpIsChannelAdmin` | 取是否子频道管理员 |
| 20 | `OpHasGuildRole` | 取是否指定频道身份组 |
| 21 | `OpDeleteGuildRole` | 删除频道身份组 |
| 22 | `OpAddGuildMemberRole` | 添加频道成员到身份组 |
| 23 | `OpRemoveGuildMemberRole` | 从身份组删除频道成员 |
| 24 | `OpRecallChannelMessage` | 撤回频道消息 |
| 25 | `OpSendChannelReply` | 发送频道引用消息 |
| 26 | `OpSendChannelTextCard` | 发送频道文字卡片 |
| 27 | `OpSendChannelCustom` | 发送频道自定义消息 |
| 28 | `OpSendChannelLargeCard` | 发送频道大图卡片 |
| 29 | `OpMuteGuildMember` | 频道成员禁言 |
| 30 | `OpMuteGuild` | 频道全员禁言 |
| 31 | `OpGetRobotID` | 取机器人 ID |
| 32 | `OpGetRobotInfo` | 取机器人信息 |
| 33 | `OpSendAdaptiveMessage` | 发送自适应消息 |
| 34 | `OpSendGroupMessage` | 发送群消息 |
| 35 | `OpSendGroupVideo` | 发送群视频 |
| 36 | `OpSendGroupAudio` | 发送群语音 |
| 37 | `OpGetFrameworkInfo` | 取框架信息 |
| 38 | `OpSendGroupMarkdown` | 发送群 Markdown |
| 39 | `OpSendGroupTextCard` | 发送群文字卡片 |
| 40 | `OpGetQQNickname` | 取某人昵称 |
| 41 | `OpSendGroupLargeCard` | 发送群大图卡片 |
| 42 | `OpSendAdaptiveLargeCard` | 发送自适应大图卡片 |
| 43 | `OpSendGroupThumbnailCard` | 发送群缩略图卡片 |
| 44 | `OpSendChannelThumbnailCard` | 向指定子频道 ID 发送缩略图卡片 |
| 45 | `OpUploadImage` | 上传图片到图床 |
| 46 | `OpRespondButton` | 响应按钮事件 |
| 47 | `OpSendChannelMarkdown` | 发送频道 Markdown |
| 48 | `OpGetRobotAppID` | 取机器人 AppID |
| 49 | `OpGetAvatar` | 取用户头像 |
| 50 | `OpGetQQAvatar` | 取 QQ 头像 |
| 51 | `OpRecallGroupMessage` | 撤回群消息 |
| 52 | `OpSendFriendMessage` | 发送好友消息 |
| 53 | `OpSendFriendVideo` | 发送好友视频 |
| 54 | `OpSendFriendAudio` | 发送好友语音 |
| 55 | `OpSendFriendMarkdown` | 发送好友 Markdown |
| 56 | `OpSendFriendTextCard` | 发送好友文字卡片 |
| 57 | `OpSendFriendLargeCard` | 发送好友大图卡片 |
| 58 | `OpSendFriendThumbnailCard` | 发送好友缩略图卡片 |
| 59 | `OpRecallFriendMessage` | 撤回好友消息 |
| 60 | `OpSendAdaptivePrivateMessage` | 发送自适应私信消息 |
| 61 | `OpAddChannelReaction` | 添加频道表情表态 |
| 62 | `OpDeleteChannelReaction` | 删除频道表情表态 |
| 63 | `OpListChannelReactionUsers` | 取表情表态用户列表 |
| 64 | `OpGetRobotStats` | 取机器人统计信息，省略数量时传 `0` 查询全部 |
| 65 | `OpSendGroupButton` | 发送群按钮消息 |
| 66 | `OpSendFriendButton` | 发送好友按钮消息 |
| 67 | `OpGetRobotToken` | 取机器人 Token |
| 68 | `OpGetRobotSecret` | 取机器人密钥 |
| 69 | `OpSendGroupFile` | 发送群文件 |
| 70 | `OpSendFriendFile` | 发送好友文件 |
| 71 | `OpSendGroupReply` | 发送群引用消息 |
| 72 | `OpSendFriendReply` | 发送好友引用消息 |
| 73 | `OpGetRobotShareLink` | 取机器人分享链接 |
| 74 | `OpGetGroupBasicInfo` | 取群基本信息 |
| 75 | `OpGetRobotGroupStatus` | 取机器人群内状态 |
| 76 | `OpListGroupJoinRequests` | 取入群申请列表 |
| 77 | `OpHandleGroupJoinRequest` | 处理入群请求 |
| 78 | `OpGetGroupMuteInfo` | 取群内禁言信息 |
| 79 | `OpIsGroupMemberMuted` | 取群内某人是否被禁言 |
| 80 | `OpIsGroupMuted` | 取群内是否全员禁言中 |
| 81 | `OpMuteGroupMembers` | 设置群成员禁言 |
| 82 | `OpIsGroupManagement` | 取是否为群管理高层 |
| 83 | `OpListGroupAutoApprovalStrategies` | 查询入群自动审批策略列表 |
| 84 | `OpCreateGroupAutoApprovalStrategy` | 创建入群自动审批策略 |
| 85 | `OpUpdateGroupAutoApprovalStrategy` | 修改入群自动审批策略 |
| 86 | `OpDeleteGroupAutoApprovalStrategy` | 删除入群自动审批策略 |
| 87 | `OpExecuteGroupAutoApprovalStrategy` | 执行入群自动审批策略 |
| 88 | `OpEditGroupAutoApprovalStrategyWhitelist` | 编辑入群自动审批策略白名单 |
| 89 | `OpGetGlobalCustomMenu` | 查询全局自定义菜单 |
| 90 | `OpEditGlobalCustomMenu` | 编辑全局自定义菜单 |
| 91 | `OpListCommandPanels` | 查询指令面板列表 |
| 92 | `OpGetCommandPanel` | 查询指令面板详细 |
| 93 | `OpCreateCommandPanel` | 创建指令面板 |
| 94 | `OpUpdateCommandPanel` | 修改指令面板 |
| 95 | `OpDeleteCommandPanel` | 删除指令面板 |
| 96 | `OpEditCommandPanelTargets` | 编辑指令面板关联对象 |
| 97 | `OpGetGroupMuteInfoEx` | 取群内禁言信息 Ex |
| 98 | `OpAt` | 艾特指定用户 |
| 99 | `OpAtEveryone` | 艾特全体成员 |
| 100 | `OpInlineCommandInput` | 生成点击后填入聊天框的 Markdown 指令 |
| 101 | `OpInlineCommandSend` | 生成点击后直接发送的 Markdown 指令 |
| 102 | `OpMentionedUserID` | 获取消息中的被艾特人 ID |
| 103 | `OpIsQuotedMessage` | 判断当前消息是否为引用回复 |
| 104 | `OpQuotedMessageContent` | 获取被引用消息的原内容 |
| 105 | `OpTextImage` | 生成图片文本代码 |
| 106 | `OpGetGroupMessageSenderIdentity` | 获取群消息发送人身份 |
| 107 | `OpKickGroupMembers` | 踢出群成员，可选拉黑 |
| 108 | `OpGetUserBasicInfo` | 获取好友基本信息 |
| 109 | `OpSendFriendMarkdownEx` | 发送好友 Markdown Ex，可使用互动召回 |
| 110 | `OpSendGroupMarkdownEx` | 发送群 Markdown Ex |
| 111 | `OpSendChannelMarkdownEx` | 发送频道 Markdown Ex |

## 图片与群消息身份 API

`BeeAPI` 和 `RobotContext` 均提供以下方法：

| 方法 | 返回 | 说明 |
|---|---|---|
| `TextImage(pathOrURL string)` | `(string, error)` | 将本地图片路径或网络图片链接转换为可嵌入消息内容的图片文本代码 |
| `GetGroupMessageSenderIdentity()` | `(int, error)` | `0` 群成员、`1` 管理员、`2` 群主。失败时返回 `-1` 和错误，解析错误含框架原始文本 |

```go
identity, err := bee.GetGroupMessageSenderIdentity()
if err != nil {
    _ = bee.Log(err.Error())
    return MessageContinue
}
if identity == 1 || identity == 2 {
    _ = bee.Log("收到群管理员或群主消息")
}
```

## 引用消息 API

引用消息接口需要使用当前回调的上下文：

```go
isQuoted, err := bee.IsQuotedMessage()
if err != nil {
    _ = bee.Log(err.Error())
    return MessageContinue
}
if isQuoted {
    original, err := bee.QuotedMessageContent()
    if err != nil {
        _ = bee.Log(err.Error())
        return MessageContinue
    }
    _ = original
}
```

两个方法均转发本次回调原文。非引用消息调用 `QuotedMessageContent()` 时，框架返回空字符串。

## 撤回、表态与查询结果

- `RecallGroupMessage`、`RecallFriendMessage`、`AddChannelReaction` 和 `DeleteChannelReaction` 返回 `error`，用于报告 IPC 调用失败。
- `AddChannelReaction`、`DeleteChannelReaction` 和 `ListChannelReactionUsers` 的 `reactionType` 和 `reactionID` 使用字符串。SDK 原样发送，包括值中的前导零。查询方法返回框架的 JSON 文本。
- `GetGuild` 和 `GetChannel` 的数值字段接受 JSON 数字和数字字符串。`GetGuild` 和 `GetGuildMember` 将带正时区偏移的 `joined_at` 处理为 `日期 时间`。`GetGuildMember` 的身份组 ID 以字符串切片返回。
- `GetFrameworkInfo` 将计数等字段读为文本。`GetGroupBasicInfo` 的 `Tags` 和 `GetGroupMuteInfo` 的 `MutedMembers` 以字符串返回，接受响应中的 JSON 数组或已有的 JSON 文本。

## 新增群管理 API

`BeeAPI` 和 `RobotContext` 均提供以下方法：

| 方法 | 返回 | 说明 |
|---|---|---|
| `GetRobotShareLink()` | `string` | 返回机器人分享链接，用于邀请用户添加机器人为好友 |
| `GetGroupBasicInfo(groupID string)` | `GroupBasicInfo` | 返回群 ID、名称、简介、分类、标签和成员数 |
| `GetRobotGroupStatus(groupID string)` | `RobotGroupStatus` | 返回机器人在群内的身份、入群时间和消息接收状态 |
| `ListGroupJoinRequests(groupID string)` | `[]GroupJoinRequest` | 返回入群申请列表，需管理员身份调用 |
| `HandleGroupJoinRequest(groupID, userID, requestID string, action int, rejectReason string, blockUser bool)` | `error` | 处理入群请求，`action` 为 0 同意、1 拒绝 |
| `GetGroupMuteInfo(groupID string)` | `GroupMuteInfo` | 返回全员禁言状态和被禁言成员列表，需管理员身份调用 |
| `GetGroupMuteInfoEx(groupID string)` | `[]GroupMuteMemberInfoEx` | 解析框架 JSON 的 `list` 全部成员，返回 ID、昵称、统一 ID 和禁言结束时间，需管理员身份调用 |
| `IsGroupMemberMuted(groupID, userID string)` | `bool` | 查询某人是否被禁言，需管理员身份调用 |
| `IsGroupMuted(groupID string)` | `bool` | 查询全员禁言是否开启，需管理员身份调用 |
| `MuteGroupMembers(groupID, userIDs string, seconds int)` | `error` | 设置成员禁言，`seconds` 为 0 表示解除禁言；多个用户 ID 用换行分隔 |
| `IsGroupManagement(groupID string)` | `bool` | 查询机器人是否为管理员或群主 |

相关结构体：

- `GroupBasicInfo`
- `RobotGroupStatus`
- `GroupJoinRequest`
- `GroupMuteInfo`
- `GroupMuteMemberInfoEx`

## 昵称 API

`RobotContext` 提供 `GetQQNickname(qqOrUserID string)` 和 `GetUserNickname(userIDOrQQ string)`；`BeeAPI` 提供 `GetUserNickname(userIDOrQQ string)`。二者均调用 40 号操作码，可传 QQ 或用户 ID，失败时框架返回空字符串。

## 入群自动审批策略 API

`BeeAPI` 和 `RobotContext` 均提供以下方法：

| 方法 | 返回 | 说明 |
|---|---|---|
| `ListGroupAutoApprovalStrategies()` | `[]GroupAutoApprovalStrategy` | 查询当前机器人的策略列表，按创建时间倒序 |
| `CreateGroupAutoApprovalStrategy(groupOpenIDs, groupIDs string, enabled bool, expireAt, remark string)` | `string` | 创建策略，成功返回策略 ID；群 OpenID 和群号二选一，多个值用换行分隔 |
| `UpdateGroupAutoApprovalStrategy(strategyID string, editType int, groupOpenIDs, groupIDs string, enabled bool, expireAt, remark string)` | `string` | 修改策略，成功返回过期时间；`editType` 为 0 增加、1 删除 |
| `DeleteGroupAutoApprovalStrategy(strategyID string)` | `error` | 删除策略 |
| `ExecuteGroupAutoApprovalStrategy(strategyID string)` | `error` | 对策略关联的全部群执行自动审批，需机器人是管理员 |
| `EditGroupAutoApprovalStrategyWhitelist(strategyID string, editType int, qq string)` | `string` | 编辑白名单，成功返回更新时间；`editType` 为 0 增加、1 删除，多个 QQ 用换行分隔 |

相关结构体：

- `GroupAutoApprovalStrategy`

## 自定义菜单和指令面板 API

`BeeAPI` 和 `RobotContext` 均提供以下方法：

| 方法 | 返回 | 说明 |
|---|---|---|
| `GetGlobalCustomMenu()` | `string` | 查询全局自定义菜单配置，返回 JSON 字符串 |
| `EditGlobalCustomMenu(menuJSON string)` | `error` | 编辑全局自定义菜单；`menuJSON` 为空表示删除菜单 |
| `ListCommandPanels(scene int)` | `string` | 根据场景查询指令面板列表，返回 JSON 字符串；`scene` 为 0 QQ好友、1 群聊、2 文字频道、3 频道私信 |
| `GetCommandPanel(panelID string)` | `string` | 查询指令面板详细，返回 JSON 字符串 |
| `CreateCommandPanel(scene, targetType int, panelConfigJSON, userIDs, groupOpenIDs string)` | `string` | 创建指令面板，成功返回面板 ID；`targetType` 为 0 所有人、1 指定范围 |
| `UpdateCommandPanel(panelID, panelConfigJSON string)` | `string` | 修改指定指令面板配置，成功返回版本号 |
| `DeleteCommandPanel(panelID string)` | `error` | 删除指定指令面板 |
| `EditCommandPanelTargets(panelID string, editType int, userIDs, groupOpenIDs string)` | `error` | 编辑指令面板关联用户或群；`editType` 为 0 增加、1 删除 |

各方法完整参数签名和类型定义直接查看根目录 `bee_sdk.go`。该文件是 SDK 的单一实现源，不拆分为大量小文件。
