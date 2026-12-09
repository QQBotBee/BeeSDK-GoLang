package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf16"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

// ==================== opcodes.go ====================
const (
	OpLog                                    = 1
	OpSendChannelMessage                     = 2
	OpSendChannelDM                          = 3
	OpListGuilds                             = 4
	OpGetGuild                               = 5
	OpListChannels                           = 6
	OpGetChannel                             = 7
	OpCreateChannel                          = 8
	OpGetChannelOnlineCount                  = 9
	OpGetGuildMember                         = 10
	OpUpdateChannel                          = 11
	OpDeleteChannel                          = 12
	OpDeleteGuildMember                      = 13
	OpListGuildRoles                         = 14
	OpCreateGuildRole                        = 15
	OpUpdateGuildRole                        = 16
	OpIsGuildOwner                           = 17
	OpIsGuildAdmin                           = 18
	OpIsChannelAdmin                         = 19
	OpHasGuildRole                           = 20
	OpDeleteGuildRole                        = 21
	OpAddGuildMemberRole                     = 22
	OpRemoveGuildMemberRole                  = 23
	OpRecallChannelMessage                   = 24
	OpSendChannelReply                       = 25
	OpSendChannelTextCard                    = 26
	OpSendChannelCustom                      = 27
	OpSendChannelLargeCard                   = 28
	OpMuteGuildMember                        = 29
	OpMuteGuild                              = 30
	OpGetRobotID                             = 31
	OpGetRobotInfo                           = 32
	OpSendAdaptiveMessage                    = 33
	OpSendGroupMessage                       = 34
	OpSendGroupVideo                         = 35
	OpSendGroupAudio                         = 36
	OpGetFrameworkInfo                       = 37
	OpSendGroupMarkdown                      = 38
	OpSendGroupTextCard                      = 39
	OpGetQQNickname                          = 40
	OpSendGroupLargeCard                     = 41
	OpSendAdaptiveLargeCard                  = 42
	OpSendGroupThumbnailCard                 = 43
	OpSendChannelThumbnailCard               = 44
	OpUploadImage                            = 45
	OpRespondButton                          = 46
	OpSendChannelMarkdown                    = 47
	OpGetRobotAppID                          = 48
	OpGetAvatar                              = 49
	OpGetQQAvatar                            = 50
	OpRecallGroupMessage                     = 51
	OpSendFriendMessage                      = 52
	OpSendFriendVideo                        = 53
	OpSendFriendAudio                        = 54
	OpSendFriendMarkdown                     = 55
	OpSendFriendTextCard                     = 56
	OpSendFriendLargeCard                    = 57
	OpSendFriendThumbnailCard                = 58
	OpRecallFriendMessage                    = 59
	OpSendAdaptivePrivateMessage             = 60
	OpAddChannelReaction                     = 61
	OpDeleteChannelReaction                  = 62
	OpListChannelReactionUsers               = 63
	OpGetRobotStats                          = 64
	OpSendGroupButton                        = 65
	OpSendFriendButton                       = 66
	OpGetRobotToken                          = 67
	OpGetRobotSecret                         = 68
	OpSendGroupFile                          = 69
	OpSendFriendFile                         = 70
	OpSendGroupReply                         = 71
	OpSendFriendReply                        = 72
	OpGetRobotShareLink                      = 73
	OpGetGroupBasicInfo                      = 74
	OpGetRobotGroupStatus                    = 75
	OpListGroupJoinRequests                  = 76
	OpHandleGroupJoinRequest                 = 77
	OpGetGroupMuteInfo                       = 78
	OpIsGroupMemberMuted                     = 79
	OpIsGroupMuted                           = 80
	OpMuteGroupMembers                       = 81
	OpIsGroupManagement                      = 82
	OpListGroupAutoApprovalStrategies        = 83
	OpCreateGroupAutoApprovalStrategy        = 84
	OpUpdateGroupAutoApprovalStrategy        = 85
	OpDeleteGroupAutoApprovalStrategy        = 86
	OpExecuteGroupAutoApprovalStrategy       = 87
	OpEditGroupAutoApprovalStrategyWhitelist = 88
	OpGetGlobalCustomMenu                    = 89
	OpEditGlobalCustomMenu                   = 90
	OpListCommandPanels                      = 91
	OpGetCommandPanel                        = 92
	OpCreateCommandPanel                     = 93
	OpUpdateCommandPanel                     = 94
	OpDeleteCommandPanel                     = 95
	OpEditCommandPanelTargets                = 96
	OpGetGroupMuteInfoEx                     = 97
	OpAt                                     = 98
	OpAtEveryone                             = 99
	OpInlineCommandInput                     = 100
	OpInlineCommandSend                      = 101
	OpMentionedUserID                        = 102
	OpIsQuotedMessage                        = 103
	OpQuotedMessageContent                   = 104
	OpTextImage                              = 105
	OpGetGroupMessageSenderIdentity          = 106
	OpKickGroupMembers                       = 107
	OpGetUserBasicInfo                       = 108
	OpSendFriendMarkdownEx                   = 109
	OpSendGroupMarkdownEx                    = 110
	OpSendChannelMarkdownEx                  = 111
)

// ==================== types.go ====================
// EventType 表示 Bee 事件类型字符串，并允许未来新增事件。
type EventType string

const (
	// EventGuildCreate 表示机器人加入新频道。
	EventGuildCreate EventType = "GUILD_CREATE"
	// EventGuildUpdate 表示频道资料发生变更。
	EventGuildUpdate EventType = "GUILD_UPDATE"
	// EventGuildDelete 表示机器人被移除或频道解散，机器人退出该频道。
	EventGuildDelete EventType = "GUILD_DELETE"
	// EventChannelCreate 表示子频道被创建。
	EventChannelCreate EventType = "CHANNEL_CREATE"
	// EventChannelUpdate 表示子频道被更新，例如修改名称或新置顶精华。
	EventChannelUpdate EventType = "CHANNEL_UPDATE"
	// EventChannelDelete 表示子频道被删除。
	EventChannelDelete EventType = "CHANNEL_DELETE"
	// EventGuildMemberAdd 表示有人加入频道。
	EventGuildMemberAdd EventType = "GUILD_MEMBER_ADD"
	// EventGuildMemberUpdate 表示频道成员资料发生变更。
	EventGuildMemberUpdate EventType = "GUILD_MEMBER_UPDATE"
	// EventGuildMemberRemove 表示某人被踢出或移除频道。
	EventGuildMemberRemove EventType = "GUILD_MEMBER_REMOVE"
	// EventMessageDelete 表示频道中有人撤回消息。
	EventMessageDelete EventType = "MESSAGE_DELETE"
	// EventMessageReactionAdd 表示有人为频道消息添加表情表态。
	EventMessageReactionAdd EventType = "MESSAGE_REACTION_ADD"
	// EventMessageReactionRemove 表示有人为频道消息删除表情表态。
	EventMessageReactionRemove EventType = "MESSAGE_REACTION_REMOVE"
	// EventForumThreadCreate 表示有人发布主题。
	EventForumThreadCreate EventType = "FORUM_THREAD_CREATE"
	// EventForumThreadUpdate 表示有人更新或修改主题。
	EventForumThreadUpdate EventType = "FORUM_THREAD_UPDATE"
	// EventForumThreadDelete 表示有人删除主题。
	EventForumThreadDelete EventType = "FORUM_THREAD_DELETE"
	// EventForumPostCreate 表示有人发布帖子。
	EventForumPostCreate EventType = "FORUM_POST_CREATE"
	// EventForumReplyDelete 表示有人删除评论。
	EventForumReplyDelete EventType = "FORUM_REPLY_DELETE"
	// EventForumPostDelete 表示有人删除帖子。
	EventForumPostDelete EventType = "FORUM_POST_DELETE"
	// EventForumReplyCreate 表示有人回复帖子或主题。
	EventForumReplyCreate EventType = "FORUM_REPLY_CREATE"
	// EventAudioLiveEnter 表示有人进入音视直播子频道。
	EventAudioLiveEnter EventType = "AUDIO_OR_LIVE_CHANNEL_MEMBER_ENTER"
	// EventAudioLiveExit 表示有人离开音视直播子频道。
	EventAudioLiveExit EventType = "AUDIO_OR_LIVE_CHANNEL_MEMBER_EXIT"

	// EventGroupAddRobot 表示机器人被添加到群聊。
	EventGroupAddRobot EventType = "GROUP_ADD_ROBOT"
	// EventGroupDelRobot 表示机器人被移出群聊。
	EventGroupDelRobot EventType = "GROUP_DEL_ROBOT"
	// EventGroupMessageReject 表示群管理员关闭通知，拒绝机器人主动消息。
	EventGroupMessageReject EventType = "GROUP_MSG_REJECT"
	// EventGroupMessageReceive 表示群管理员开启通知，接受机器人主动消息。
	EventGroupMessageReceive EventType = "GROUP_MSG_RECEIVE"
	// EventFriendAdd 表示用户添加机器人为好友。
	EventFriendAdd EventType = "FRIEND_ADD"
	// EventFriendDelete 表示用户删除机器人好友。
	EventFriendDelete EventType = "FRIEND_DEL"
	// EventC2CMessageReject 表示好友关闭通知，拒绝机器人主动私聊消息。
	EventC2CMessageReject EventType = "C2C_MSG_REJECT"
	// EventC2CMessageReceive 表示好友开启通知，接受机器人主动私聊消息。
	EventC2CMessageReceive EventType = "C2C_MSG_RECEIVE"
	// EventGroupMemberAdd 表示有人加入群聊。
	EventGroupMemberAdd EventType = "GROUP_MEMBER_ADD"
	// EventGroupMemberRemove 表示某人被踢出或移除群聊。
	EventGroupMemberRemove EventType = "GROUP_MEMBER_REMOVE"
	// EventGroupJoinRequest 表示有人申请加入群聊。
	EventGroupJoinRequest EventType = "GROUP_JOIN_REQUEST"

	// EventInteractionCreate 表示有人触发按钮回调，频道、群聊和私聊场景共用此事件值。
	// 频道通过 onChannelEvent 接收，群聊和私聊通过 onCommonEvent 接收。
	EventInteractionCreate EventType = "INTERACTION_CREATE"
)

// GuildInfo 表示频道详细信息。
type GuildInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	IconURL     string `json:"icon"`
	OwnerID     string `json:"owner_id"`
	JoinedAt    string `json:"joined_at"`
	MemberCount int    `json:"member_count"`
	MaxMembers  int    `json:"max_members"`
	Description string `json:"description"`
}

// ChannelInfo 表示子频道详细信息。
type ChannelInfo struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Type            int    `json:"type"`
	SubType         int    `json:"sub_type"`
	ParentID        string `json:"parent_id"`
	OwnerID         string `json:"owner_id"`
	PrivateType     int    `json:"private_type"`
	SpeakPermission int    `json:"speak_permission"`
	ApplicationID   int    `json:"application_id"`
}

// GuildMemberInfo 表示频道成员详细信息。
type GuildMemberInfo struct {
	UserName  string
	NickName  string
	AvatarURL string
	JoinedAt  string
	Roles     []string
}

// UnmarshalJSON 解析框架返回的频道成员 JSON。
func (v *GuildMemberInfo) UnmarshalJSON(data []byte) error {
	var raw struct {
		User struct {
			Name   string `json:"name"`
			Avatar string `json:"avatar"`
		} `json:"user"`
		Nick     string        `json:"nick"`
		JoinedAt string        `json:"joined_at"`
		Roles    []beeJSONText `json:"roles"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v.UserName, v.NickName, v.AvatarURL = raw.User.Name, raw.Nick, raw.User.Avatar
	v.JoinedAt = beeJoinedAt(raw.JoinedAt)
	v.Roles = nil
	if raw.Roles != nil {
		v.Roles = make([]string, len(raw.Roles))
		for i, role := range raw.Roles {
			v.Roles[i] = string(role)
		}
	}
	return nil
}

// FrameworkInfo 表示 Bee 框架信息。
type FrameworkInfo struct {
	Name        string `json:"name"`
	Version     string `json:"ver"`
	Sent        string `json:"send"`
	Received    string `json:"receive"`
	AccountType string `json:"type"`
	Uptime      string `json:"time"`
}

// RobotInfo 表示机器人账号信息。
type RobotInfo struct {
	ID        string `json:"id"`
	Name      string `json:"username"`
	AvatarURL string `json:"avatar"`
}

// UserBasicInfo 表示指定好友的基本信息。
type UserBasicInfo struct {
	Nickname    string
	AvatarURL   string
	ReceivePush bool   // 是否接收主动推送。
	UnionOpenID string // 跨应用关联用户的 OpenID。
}

// GroupBasicInfo 表示群聊基本信息。
type GroupBasicInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"desc"`
	Type        string `json:"type"`
	Tags        string `json:"tag"`
	MemberCount int    `json:"num"`
}

// RobotGroupStatus 表示机器人在指定群内的状态。
type RobotGroupStatus struct {
	RobotID     string `json:"id"`
	JoinedAt    string `json:"date"`
	ReceivePush bool   `json:"send"`
	MessageType int    `json:"type"`
	Power       int    `json:"power"`
}

// GroupJoinRequest 表示一条入群申请。
type GroupJoinRequest struct {
	RequestID string `json:"joinId"`
	RiskTips  string `json:"tips"`
	OpenID    string `json:"openId"`
	UserID    string `json:"userId"`
	UserNick  string `json:"userNick"`
	Date      string `json:"date"`
	Type      int    `json:"type"`
	InvitedBy string `json:"invitedBy"`
	IsBot     bool   `json:"bot"`
	Content   string `json:"content"`
}

// GroupMuteInfo 表示群禁言状态。
type GroupMuteInfo struct {
	AllMuted     bool   `json:"all"`
	MutedMembers string `json:"list"`
}

// GroupMuteMemberInfoEx 表示一名群内被禁言成员的详细信息。
type GroupMuteMemberInfoEx struct {
	UserID      string `json:"id"`
	MuteEndTime string `json:"end"`
	Nickname    string `json:"nick"`
	UnionOpenID string `json:"union_openid"`
}

// GroupAutoApprovalStrategy 表示一条入群自动审批策略。
type GroupAutoApprovalStrategy struct {
	StrategyID         string   `json:"strategy_id"`
	GroupOpenIDs       []string `json:"group_openids"`
	GroupIDs           []string `json:"group_ids"`
	IsEnabled          bool     `json:"is_enable"`
	ExpireAt           string   `json:"expire_at"`
	CreatedAt          string   `json:"created_at"`
	UpdatedAt          string   `json:"updated_at"`
	Remark             string   `json:"remark"`
	WhitelistUserCount int64    `json:"whitelist_user_count"`
}

// MarkdownParam 表示 Markdown 模板的一组键和值。
type MarkdownParam struct{ Key, Value string }

// MarkdownMessage 表示原生或模板 Markdown 消息参数。
// Native 和 Params 中来自 Bee 的文本应保留已有的 \uXXXX。
type MarkdownMessage struct {
	// Native 是原生 Markdown 正文，可用 ![#宽px #高px](图片地址) 指定图片的显示宽高。
	Native        string
	TemplateIndex int
	TemplateID    string
	Params        []MarkdownParam
	KeyboardJSON  string
	KeyboardID    string
}

// Button 表示 Markdown 自定义键盘中的一个按钮。
type Button struct {
	// ID 为空时，BuildKeyboard 按行列位置生成按钮 ID。
	ID string
	// GroupID 仅对 Type 为 1 的回调按钮生效。
	GroupID      string
	Label        string
	VisitedLabel string
	Style        int
	// Type 为 0 时跳转，为 1 时触发按钮回调，为 2 时填入聊天指令。
	Type int
	// Permission 为 0 时用 UserIDs 指定用户，为 1 时限管理员，为 2 时允许所有人。
	Permission int
	UserIDs    []string
	RoleIDs    []string
	// Data 在回调按钮中作为 button_data 返回，在指令按钮中作为聊天指令。
	// 点击后需要基于用户原消息回复时，在 Data 中携带原消息 ID 和动作标识。
	Data   string
	Reply  bool
	Enter  bool
	Anchor int
	// Deprecated: QQ 已废弃 click_limit 字段。
	ClickLimit           int
	AtBotShowChannelList bool
	UnsupportTips        string
	Modal                *ButtonModal
}

// ButtonModal 配置点击按钮后的二次确认。Content 非空时启用确认。
type ButtonModal struct {
	Content     string `json:"content,omitempty"`
	ConfirmText string `json:"confirm_text,omitempty"`
	CancelText  string `json:"cancel_text,omitempty"`
}

// ==================== api.go ====================
// beeJSONText accepts the numeric values that the Easy Language SDK reads as text.
type beeJSONText string

func (value *beeJSONText) UnmarshalJSON(data []byte) error {
	text, err := jsonRawScalarText(data)
	if err == nil {
		*value = beeJSONText(text)
	}
	return err
}

type beeJSONInt int

func (value *beeJSONInt) UnmarshalJSON(data []byte) error {
	text, err := jsonRawScalarText(data)
	if err != nil {
		return err
	}
	if text == "" {
		*value = 0
		return nil
	}
	number, err := strconv.Atoi(text)
	if err == nil {
		*value = beeJSONInt(number)
	}
	return err
}

// beeJSONArrayText accepts both the array in the framework response and existing JSON text.
type beeJSONArrayText string

func (value *beeJSONArrayText) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '[' {
		var compact bytes.Buffer
		if err := json.Compact(&compact, data); err != nil {
			return err
		}
		*value = beeJSONArrayText(compact.String())
		return nil
	}
	return json.Unmarshal(data, (*string)(value))
}

func beeJoinedAt(value string) string {
	date, clock, hasDate := strings.Cut(value, "T")
	clock, _, hasOffset := strings.Cut(clock, "+")
	if hasDate && hasOffset {
		return date + " " + clock
	}
	return value
}

func decodeCall[T any](ctx *RobotContext, op int, args ...string) (T, error) {
	var result T
	out, err := ctx.Call(op, args...)
	if err != nil {
		return result, err
	}
	if out == "" {
		return result, errors.New("框架返回空数据")
	}
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		return result, err
	}
	return result, nil
}

// Log 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) Log(content string) error { _, err := ctx.Call(OpLog, content); return err }

// ListGuilds 返回框架的频道列表文本。
func (ctx *RobotContext) ListGuilds() (string, error) { return ctx.Call(OpListGuilds) }

// GetGuild 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) GetGuild(id string) (GuildInfo, error) {
	type response struct {
		GuildInfo
		MemberCount beeJSONInt `json:"member_count"`
		MaxMembers  beeJSONInt `json:"max_members"`
	}
	out, err := decodeCall[response](ctx, OpGetGuild, id)
	out.GuildInfo.MemberCount = int(out.MemberCount)
	out.GuildInfo.MaxMembers = int(out.MaxMembers)
	out.GuildInfo.JoinedAt = beeJoinedAt(out.GuildInfo.JoinedAt)
	return out.GuildInfo, err
}

// ListChannels 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) ListChannels(guildID string) (string, error) {
	return ctx.Call(OpListChannels, guildID)
}

// GetChannel 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) GetChannel(id string) (ChannelInfo, error) {
	type response struct {
		ChannelInfo
		Type            beeJSONInt `json:"type"`
		SubType         beeJSONInt `json:"sub_type"`
		PrivateType     beeJSONInt `json:"private_type"`
		SpeakPermission beeJSONInt `json:"speak_permission"`
		ApplicationID   beeJSONInt `json:"application_id"`
	}
	out, err := decodeCall[response](ctx, OpGetChannel, id)
	out.ChannelInfo.Type = int(out.Type)
	out.ChannelInfo.SubType = int(out.SubType)
	out.ChannelInfo.PrivateType = int(out.PrivateType)
	out.ChannelInfo.SpeakPermission = int(out.SpeakPermission)
	out.ChannelInfo.ApplicationID = int(out.ApplicationID)
	return out.ChannelInfo, err
}

// CreateChannel 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) CreateChannel(guildID, name string, channelType, subType, privateType, speakPermission, applicationID int) (bool, error) {
	return ctx.CallBool(OpCreateChannel, guildID, name, intText(channelType), intText(subType), intText(privateType), intText(speakPermission), intText(applicationID))
}

// GetChannelOnlineCount 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) GetChannelOnlineCount(id string) (string, error) {
	return ctx.Call(OpGetChannelOnlineCount, id)
}

// GetGuildMember 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) GetGuildMember(guildID, userID string) (GuildMemberInfo, error) {
	return decodeCall[GuildMemberInfo](ctx, OpGetGuildMember, guildID, userID)
}

// UpdateChannel 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) UpdateChannel(channelID, name string, privateType, speakPermission int) (bool, error) {
	return ctx.CallBool(OpUpdateChannel, channelID, name, intText(privateType), intText(speakPermission))
}

// DeleteChannel 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) DeleteChannel(id string) (bool, error) {
	return ctx.CallBool(OpDeleteChannel, id)
}

// DeleteGuildMember 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) DeleteGuildMember(guildID, userID string, recallDays int, blacklist bool) (bool, error) {
	return ctx.CallBool(OpDeleteGuildMember, guildID, userID, intText(recallDays), boolText(blacklist))
}

// ListGuildRoles 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) ListGuildRoles(guildID string) (string, error) {
	return ctx.Call(OpListGuildRoles, guildID)
}

// CreateGuildRole 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) CreateGuildRole(guildID, name string, color int, hoist bool) (string, error) {
	return ctx.Call(OpCreateGuildRole, guildID, name, intText(color), boolText(hoist))
}

// UpdateGuildRole 修改频道身份组。name 为空、color 为 -1 时表示对应项不修改；hoist 为 nil 时不修改展示状态。
func (ctx *RobotContext) UpdateGuildRole(guildID, roleID, name string, color int, hoist *bool) error {
	hoistText := ""
	if hoist != nil {
		hoistText = boolText(*hoist)
	}
	_, err := ctx.Call(OpUpdateGuildRole, guildID, roleID, name, intText(color), hoistText)
	return err
}

// IsGuildOwner 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) IsGuildOwner(guildID, userID string) (bool, error) {
	return ctx.CallBool(OpIsGuildOwner, guildID, userID)
}

// IsGuildAdmin 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) IsGuildAdmin(guildID, userID string) (bool, error) {
	return ctx.CallBool(OpIsGuildAdmin, guildID, userID)
}

// IsChannelAdmin 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) IsChannelAdmin(guildID, userID string) (bool, error) {
	return ctx.CallBool(OpIsChannelAdmin, guildID, userID)
}

// HasGuildRole 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) HasGuildRole(guildID, userID, roleID string) (bool, error) {
	return ctx.CallBool(OpHasGuildRole, guildID, userID, roleID)
}

// DeleteGuildRole 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) DeleteGuildRole(guildID, roleID string) error {
	_, err := ctx.Call(OpDeleteGuildRole, guildID, roleID)
	return err
}

// AddGuildMemberRole 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) AddGuildMemberRole(guildID, userID, roleID string) error {
	_, err := ctx.Call(OpAddGuildMemberRole, guildID, userID, roleID)
	return err
}

// RemoveGuildMemberRole 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) RemoveGuildMemberRole(guildID, userID, roleID string) error {
	_, err := ctx.Call(OpRemoveGuildMemberRole, guildID, userID, roleID)
	return err
}

// RecallChannelMessage 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) RecallChannelMessage(channelID, messageID string, hideTip bool) error {
	_, err := ctx.Call(OpRecallChannelMessage, channelID, messageID, boolText(hideTip))
	return err
}

// MuteGuildMember 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) MuteGuildMember(guildID, userID string, seconds int) error {
	_, err := ctx.Call(OpMuteGuildMember, guildID, userID, intText(seconds))
	return err
}

// MuteGuild 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) MuteGuild(guildID string, seconds int) error {
	_, err := ctx.Call(OpMuteGuild, guildID, intText(seconds))
	return err
}

// GetRobotID 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) GetRobotID() (string, error) { return ctx.Call(OpGetRobotID) }

// GetRobotInfo 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) GetRobotInfo() (RobotInfo, error) {
	return decodeCall[RobotInfo](ctx, OpGetRobotInfo)
}

// GetFrameworkInfo 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) GetFrameworkInfo() (FrameworkInfo, error) {
	type response struct {
		FrameworkInfo
		Sent        beeJSONText `json:"send"`
		Received    beeJSONText `json:"receive"`
		AccountType beeJSONText `json:"type"`
		Uptime      beeJSONText `json:"time"`
	}
	out, err := decodeCall[response](ctx, OpGetFrameworkInfo)
	out.FrameworkInfo.Sent = string(out.Sent)
	out.FrameworkInfo.Received = string(out.Received)
	out.FrameworkInfo.AccountType = string(out.AccountType)
	out.FrameworkInfo.Uptime = string(out.Uptime)
	return out.FrameworkInfo, err
}

// GetQQNickname 获取 QQ 或用户 ID 对应的昵称，失败时框架返回空字符串。
func (ctx *RobotContext) GetQQNickname(qqOrUserID string) (string, error) {
	return ctx.GetUserNickname(qqOrUserID)
}

// GetUserNickname 获取 QQ 或用户 ID 对应的昵称，失败时框架返回空字符串。
func (ctx *RobotContext) GetUserNickname(userIDOrQQ string) (string, error) {
	return ctx.Call(OpGetQQNickname, userIDOrQQ)
}

// GetUserBasicInfo 获取指定好友的昵称、头像、主动推送状态和 UnionOpenID。
func (ctx *RobotContext) GetUserBasicInfo(userID string) (UserBasicInfo, error) {
	out, err := ctx.Call(OpGetUserBasicInfo, userID)
	if err != nil {
		return UserBasicInfo{}, err
	}
	fields := strings.Split(out, BeeSeparator)
	if len(fields) < 4 {
		return UserBasicInfo{}, errors.New("框架返回的用户基本信息不足 4 个字段")
	}
	return UserBasicInfo{
		Nickname:    fields[0],
		AvatarURL:   fields[1],
		ReceivePush: beeLogicalReply(fields[2]),
		UnionOpenID: fields[3],
	}, nil
}

// UploadImage 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) UploadImage(pathOrURL string) (string, error) {
	return ctx.Call(OpUploadImage, pathOrURL)
}

// RespondButton 使用显式传入的点击事件 ID 应答，responseType 为 0 时确认成功。
// 群回调的 Bee 文本包装可能将按钮事件 ID 放在 JSON 外，校验后可将该 ID 传给 eventID。
func (ctx *RobotContext) RespondButton(eventID string, responseType int) (string, error) {
	return ctx.Call(OpRespondButton, eventID, intText(responseType))
}

// GetRobotAppID 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) GetRobotAppID() (string, error) { return ctx.Call(OpGetRobotAppID) }

// GetAvatar 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) GetAvatar(userID string, size int) (string, error) {
	return ctx.Call(OpGetAvatar, userID, intText(size))
}

// GetQQAvatar 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) GetQQAvatar(qq string, size int) (string, error) {
	return ctx.Call(OpGetQQAvatar, qq, intText(size))
}

// RecallGroupMessage 撤回群消息。error 表示 IPC 调用失败。
func (ctx *RobotContext) RecallGroupMessage(groupID, messageID string) error {
	_, err := ctx.Call(OpRecallGroupMessage, groupID, messageID)
	return err
}

// RecallFriendMessage 撤回机器人发送的好友消息。error 表示 IPC 调用失败。
func (ctx *RobotContext) RecallFriendMessage(friendID, messageID string) error {
	_, err := ctx.Call(OpRecallFriendMessage, friendID, messageID)
	return err
}

// AddChannelReaction 按表情类型和表情 ID 的原始文本发表表情表态。
func (ctx *RobotContext) AddChannelReaction(channelID, messageID, reactionType, reactionID string) error {
	_, err := ctx.Call(OpAddChannelReaction, channelID, messageID, reactionType, reactionID)
	return err
}

// DeleteChannelReaction 按表情类型和表情 ID 的原始文本删除表情表态。
func (ctx *RobotContext) DeleteChannelReaction(channelID, messageID, reactionType, reactionID string) error {
	_, err := ctx.Call(OpDeleteChannelReaction, channelID, messageID, reactionType, reactionID)
	return err
}

// ListChannelReactionUsers 按表情类型和表情 ID 的原始文本查询表态用户，返回框架 JSON。
func (ctx *RobotContext) ListChannelReactionUsers(channelID, messageID, reactionType, reactionID string) (string, error) {
	return ctx.Call(OpListChannelReactionUsers, channelID, messageID, reactionType, reactionID)
}

// GetRobotStats 查询机器人统计信息。limit 为 nil 或指向 0 时查询全部。
func (ctx *RobotContext) GetRobotStats(limit *int) (string, error) {
	count := 0
	if limit != nil {
		count = *limit
	}
	return ctx.Call(OpGetRobotStats, intText(count))
}

// GetRobotToken 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) GetRobotToken() (string, error) { return ctx.Call(OpGetRobotToken) }

// GetRobotSecret 封装对应的 Bee 框架 API；参数和返回值与方法签名一致。
func (ctx *RobotContext) GetRobotSecret() (string, error) { return ctx.Call(OpGetRobotSecret) }

// GetRobotShareLink 返回机器人分享链接，用于邀请用户添加机器人为好友。
func (ctx *RobotContext) GetRobotShareLink() (string, error) {
	return ctx.Call(OpGetRobotShareLink)
}

// GetGroupBasicInfo 返回群聊基本信息。
func (ctx *RobotContext) GetGroupBasicInfo(groupID string) (GroupBasicInfo, error) {
	type response struct {
		GroupBasicInfo
		Tags beeJSONArrayText `json:"tag"`
	}
	out, err := decodeCall[response](ctx, OpGetGroupBasicInfo, groupID)
	out.GroupBasicInfo.Tags = string(out.Tags)
	return out.GroupBasicInfo, err
}

// GetRobotGroupStatus 返回机器人在指定群内的状态。
func (ctx *RobotContext) GetRobotGroupStatus(groupID string) (RobotGroupStatus, error) {
	return decodeCall[RobotGroupStatus](ctx, OpGetRobotGroupStatus, groupID)
}

// ListGroupJoinRequests 返回指定群的入群申请列表；需管理员身份调用。
func (ctx *RobotContext) ListGroupJoinRequests(groupID string) ([]GroupJoinRequest, error) {
	return decodeCall[[]GroupJoinRequest](ctx, OpListGroupJoinRequests, groupID)
}

// HandleGroupJoinRequest 处理入群请求；action 为 0 表示同意，1 表示拒绝。
func (ctx *RobotContext) HandleGroupJoinRequest(groupID, userID, requestID string, action int, rejectReason string, blockUser bool) error {
	_, err := ctx.Call(OpHandleGroupJoinRequest, groupID, userID, requestID, intText(action), rejectReason, easyLanguageBoolText(blockUser))
	return err
}

// GetGroupMuteInfo 返回指定群的禁言状态；需管理员身份调用。
func (ctx *RobotContext) GetGroupMuteInfo(groupID string) (GroupMuteInfo, error) {
	type response struct {
		GroupMuteInfo
		MutedMembers beeJSONArrayText `json:"list"`
	}
	out, err := decodeCall[response](ctx, OpGetGroupMuteInfo, groupID)
	out.GroupMuteInfo.MutedMembers = string(out.MutedMembers)
	return out.GroupMuteInfo, err
}

// GetGroupMuteInfoEx 返回指定群内被禁言成员的详细列表；需管理员身份调用。
func (ctx *RobotContext) GetGroupMuteInfoEx(groupID string) ([]GroupMuteMemberInfoEx, error) {
	type response struct {
		List []GroupMuteMemberInfoEx `json:"list"`
	}
	result, err := decodeCall[response](ctx, OpGetGroupMuteInfoEx, groupID)
	if err != nil {
		return nil, err
	}
	return result.List, nil
}

// IsGroupMemberMuted 查询指定群成员是否被禁言；需管理员身份调用。
func (ctx *RobotContext) IsGroupMemberMuted(groupID, userID string) (bool, error) {
	return ctx.CallBool(OpIsGroupMemberMuted, groupID, userID)
}

// IsGroupMuted 查询指定群是否开启全员禁言；需管理员身份调用。
func (ctx *RobotContext) IsGroupMuted(groupID string) (bool, error) {
	return ctx.CallBool(OpIsGroupMuted, groupID)
}

// MuteGroupMembers 设置群成员禁言秒数，传 0 表示解除禁言；userIDs 支持用换行分隔多个用户。
func (ctx *RobotContext) MuteGroupMembers(groupID, userIDs string, seconds int) error {
	_, err := ctx.Call(OpMuteGroupMembers, groupID, userIDs, intText(seconds))
	return err
}

// KickGroupMembers 将成员移出群聊；userIDs 用 # 分隔，单次最多 20 个。
// blockUser 为 true 时不再接收这些成员的加群申请，通常传 false；成功返回空文本。
func (ctx *RobotContext) KickGroupMembers(groupID, userIDs string, blockUser bool) (string, error) {
	return ctx.Call(OpKickGroupMembers, groupID, userIDs, easyLanguageBoolText(blockUser))
}

// IsGroupManagement 查询机器人是否为指定群的管理员或群主。
func (ctx *RobotContext) IsGroupManagement(groupID string) (bool, error) {
	return ctx.CallBool(OpIsGroupManagement, groupID)
}

// ListGroupAutoApprovalStrategies 查询当前机器人的入群自动审批策略列表，按创建时间倒序。
func (ctx *RobotContext) ListGroupAutoApprovalStrategies() ([]GroupAutoApprovalStrategy, error) {
	return decodeCall[[]GroupAutoApprovalStrategy](ctx, OpListGroupAutoApprovalStrategies)
}

// CreateGroupAutoApprovalStrategy 创建入群自动审批策略，成功返回策略 ID。
func (ctx *RobotContext) CreateGroupAutoApprovalStrategy(groupOpenIDs, groupIDs string, enabled bool, expireAt, remark string) (string, error) {
	return ctx.Call(OpCreateGroupAutoApprovalStrategy, groupOpenIDs, groupIDs, easyLanguageBoolText(enabled), expireAt, remark)
}

// UpdateGroupAutoApprovalStrategy 修改入群自动审批策略，成功返回过期时间。
func (ctx *RobotContext) UpdateGroupAutoApprovalStrategy(strategyID string, editType int, groupOpenIDs, groupIDs string, enabled bool, expireAt, remark string) (string, error) {
	return ctx.Call(OpUpdateGroupAutoApprovalStrategy, strategyID, intText(editType), groupOpenIDs, groupIDs, easyLanguageBoolText(enabled), expireAt, remark)
}

// DeleteGroupAutoApprovalStrategy 删除入群自动审批策略。
func (ctx *RobotContext) DeleteGroupAutoApprovalStrategy(strategyID string) error {
	_, err := ctx.Call(OpDeleteGroupAutoApprovalStrategy, strategyID)
	return err
}

// ExecuteGroupAutoApprovalStrategy 对策略关联的全部群执行自动审批。
func (ctx *RobotContext) ExecuteGroupAutoApprovalStrategy(strategyID string) error {
	_, err := ctx.Call(OpExecuteGroupAutoApprovalStrategy, strategyID)
	return err
}

// EditGroupAutoApprovalStrategyWhitelist 编辑策略白名单，成功返回更新时间。
func (ctx *RobotContext) EditGroupAutoApprovalStrategyWhitelist(strategyID string, editType int, qq string) (string, error) {
	return ctx.Call(OpEditGroupAutoApprovalStrategyWhitelist, strategyID, intText(editType), qq)
}

// GetGlobalCustomMenu 查询全局自定义菜单配置，返回 JSON 字符串。
func (ctx *RobotContext) GetGlobalCustomMenu() (string, error) {
	return ctx.Call(OpGetGlobalCustomMenu)
}

// EditGlobalCustomMenu 编辑全局自定义菜单；menuJSON 为空表示删除菜单。
func (ctx *RobotContext) EditGlobalCustomMenu(menuJSON string) error {
	_, err := ctx.Call(OpEditGlobalCustomMenu, menuJSON)
	return err
}

// ListCommandPanels 根据场景查询指令面板列表，返回 JSON 字符串。
func (ctx *RobotContext) ListCommandPanels(scene int) (string, error) {
	return ctx.Call(OpListCommandPanels, intText(scene))
}

// GetCommandPanel 查询指令面板详细，返回 JSON 字符串。
func (ctx *RobotContext) GetCommandPanel(panelID string) (string, error) {
	return ctx.Call(OpGetCommandPanel, panelID)
}

// CreateCommandPanel 创建指令面板，成功返回面板 ID。
func (ctx *RobotContext) CreateCommandPanel(scene, targetType int, panelConfigJSON, userIDs, groupOpenIDs string) (string, error) {
	return ctx.Call(OpCreateCommandPanel, intText(scene), intText(targetType), panelConfigJSON, userIDs, groupOpenIDs)
}

// UpdateCommandPanel 修改指定指令面板配置，成功返回本次修改的版本号。
func (ctx *RobotContext) UpdateCommandPanel(panelID, panelConfigJSON string) (string, error) {
	return ctx.Call(OpUpdateCommandPanel, panelID, panelConfigJSON)
}

// DeleteCommandPanel 删除指定指令面板。
func (ctx *RobotContext) DeleteCommandPanel(panelID string) error {
	_, err := ctx.Call(OpDeleteCommandPanel, panelID)
	return err
}

// EditCommandPanelTargets 对指定指令面板关联的用户或群进行添加或删除操作。
func (ctx *RobotContext) EditCommandPanelTargets(panelID string, editType int, userIDs, groupOpenIDs string) error {
	_, err := ctx.Call(OpEditCommandPanelTargets, panelID, intText(editType), userIDs, groupOpenIDs)
	return err
}

// At 通过 Bee API 生成艾特指定用户的文本代码。
func (ctx *RobotContext) At(userID string) (string, error) {
	return ctx.Call(OpAt, userID)
}

// AtEveryone 通过 Bee API 生成艾特全体成员的文本代码。
func (ctx *RobotContext) AtEveryone() (string, error) {
	return ctx.Call(OpAtEveryone)
}

// InlineCommandInputText 通过 Bee API 生成点击后填入聊天框但不发送的 Markdown 指令。
func (ctx *RobotContext) InlineCommandInputText(label, command string) (string, error) {
	return ctx.Call(OpInlineCommandInput, label, command)
}

// InlineCommand 通过 Bee API 生成点击后直接发送的 Markdown 指令。
func (ctx *RobotContext) InlineCommand(label, command string) (string, error) {
	return ctx.Call(OpInlineCommandSend, label, command)
}

// MentionedUserID 通过 Bee API 获取消息中的被艾特人 ID。
func (ctx *RobotContext) MentionedUserID(content string) (string, error) {
	return ctx.Call(OpMentionedUserID, content)
}

// IsQuotedMessage 根据当前回调原文判断消息是否为引用回复。
func (ctx *RobotContext) IsQuotedMessage() (bool, error) {
	out, err := ctx.callWithRobotJSON(OpIsQuotedMessage)
	return beeLogicalReply(out), err
}

// QuotedMessageContent 根据当前回调原文获取被引用消息的原内容。
func (ctx *RobotContext) QuotedMessageContent() (string, error) {
	return ctx.callWithRobotJSON(OpQuotedMessageContent)
}

// TextImage 生成可用于消息内容的图片文本代码。
func (ctx *RobotContext) TextImage(pathOrURL string) (string, error) {
	return ctx.Call(OpTextImage, pathOrURL)
}

// GetGroupMessageSenderIdentity 根据当前群消息回调原文返回发送人身份：0 群成员，1 管理员，2 群主。
// 调用或解析失败时返回 -1 和错误。
func (ctx *RobotContext) GetGroupMessageSenderIdentity() (int, error) {
	out, err := ctx.callWithRobotJSON(OpGetGroupMessageSenderIdentity)
	if err != nil {
		return -1, err
	}
	identity, err := strconv.Atoi(out)
	if err != nil {
		return -1, fmt.Errorf("解析群消息发送人身份，框架原始返回值 [%s]: %w", out, err)
	}
	return identity, nil
}

// ==================== messages.go ====================
// sendMessage 将 content 原样交给 Call，保留框架文本中已有的 \uXXXX。
func sendMessage(ctx *RobotContext, op int, target, content, media string, deleteMedia, active bool, recallInteraction *bool) (string, error) {
	messageID, eventID := activeIDs(ctx, active)
	args := []string{target, content, media, boolText(deleteMedia), messageID, eventID}
	if recallInteraction != nil {
		args = append(args, boolText(*recallInteraction))
	}
	return ctx.Call(op, args...)
}

func sendMedia(ctx *RobotContext, op int, target, file string, deleteFile, active bool, recallInteraction *bool) (string, error) {
	messageID, eventID := activeIDs(ctx, active)
	args := []string{target, file, boolText(deleteFile), messageID, eventID}
	if recallInteraction != nil {
		args = append(args, boolText(*recallInteraction))
	}
	return ctx.Call(op, args...)
}

// sendReply 保留引用回复正文中已有的 \uXXXX，由 Bee 在处理消息时解析。
func sendReply(ctx *RobotContext, op int, target, quotedMessageID, content, image string, deleteImage, active bool, recallInteraction *bool) (string, error) {
	messageID, eventID := activeIDs(ctx, active)
	args := []string{target, quotedMessageID, content, image, boolText(deleteImage), messageID, eventID}
	if recallInteraction != nil {
		args = append(args, boolText(*recallInteraction))
	}
	return ctx.Call(op, args...)
}

// sendCard 保留卡片标题、预览和正文中已有的 \uXXXX。
func sendCard(ctx *RobotContext, op int, target string, fields []string, active bool, recallInteraction *bool) (string, error) {
	messageID, eventID := activeIDs(ctx, active)
	args := append([]string{target}, fields...)
	args = append(args, messageID, eventID)
	if recallInteraction != nil {
		args = append(args, boolText(*recallInteraction))
	}
	return ctx.Call(op, args...)
}

// markdownArgs 保留 Markdown 正文、模板参数及按钮 JSON 中已有的转义。
func markdownArgs(ctx *RobotContext, target string, message MarkdownMessage, active bool, recallInteraction *bool) []string {
	args := []string{target, message.Native, intText(message.TemplateIndex), message.TemplateID}
	for i := 0; i < 10; i++ {
		if i < len(message.Params) {
			args = append(args, message.Params[i].Key, message.Params[i].Value)
		} else {
			args = append(args, "", "")
		}
	}
	messageID, eventID := activeIDs(ctx, active)
	args = append(args, messageID, message.KeyboardJSON, eventID, message.KeyboardID)
	if recallInteraction != nil {
		args = append(args, boolText(*recallInteraction))
	}
	return args
}

// SendChannelMessage 向子频道发送消息，返回框架给出的消息 ID 或失败原因文本。
// active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendChannelMessage(channelID, content, image string, deleteImage, active bool) (string, error) {
	return sendMessage(ctx, OpSendChannelMessage, channelID, content, image, deleteImage, active, nil)
}

// SendChannelDM 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendChannelDM(guildID, content, image string, deleteImage, active bool) (string, error) {
	return sendMessage(ctx, OpSendChannelDM, guildID, content, image, deleteImage, active, nil)
}

// SendAdaptiveMessage 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendAdaptiveMessage(sourceID, content, image string, deleteImage, active bool) (string, error) {
	return sendMessage(ctx, OpSendAdaptiveMessage, sourceID, content, image, deleteImage, active, nil)
}

// SendGroupMessage 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendGroupMessage(groupID, content, image string, deleteImage, active bool) (string, error) {
	return sendMessage(ctx, OpSendGroupMessage, groupID, content, image, deleteImage, active, nil)
}

// SendFriendMessage 发送好友消息。active 为 true 时使用主动消息模式。
// 在群消息回调中，使用本次回调的上下文，把 friendID 设为发送者的 userID，
// 并将 active 设为 false，即可被动私聊回复。发送者须与机器人为好友。
func (ctx *RobotContext) SendFriendMessage(friendID, content, image string, deleteImage, active, recallInteraction bool) (string, error) {
	return sendMessage(ctx, OpSendFriendMessage, friendID, content, image, deleteImage, active, &recallInteraction)
}

// SendAdaptivePrivateMessage 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendAdaptivePrivateMessage(sourceID, content, image string, deleteImage, active bool) (string, error) {
	return sendMessage(ctx, OpSendAdaptivePrivateMessage, sourceID, content, image, deleteImage, active, nil)
}

// SendGroupVideo 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendGroupVideo(groupID, file string, deleteFile, active bool) (string, error) {
	return sendMedia(ctx, OpSendGroupVideo, groupID, file, deleteFile, active, nil)
}

// SendGroupAudio 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendGroupAudio(groupID, file string, deleteFile, active bool) (string, error) {
	return sendMedia(ctx, OpSendGroupAudio, groupID, file, deleteFile, active, nil)
}

// SendFriendVideo 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendFriendVideo(friendID, file string, deleteFile, active, recallInteraction bool) (string, error) {
	return sendMedia(ctx, OpSendFriendVideo, friendID, file, deleteFile, active, &recallInteraction)
}

// SendFriendAudio 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendFriendAudio(friendID, file string, deleteFile, active, recallInteraction bool) (string, error) {
	return sendMedia(ctx, OpSendFriendAudio, friendID, file, deleteFile, active, &recallInteraction)
}

// SendGroupFile 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendGroupFile(groupID, file string, deleteFile, active bool) (string, error) {
	return sendMedia(ctx, OpSendGroupFile, groupID, file, deleteFile, active, nil)
}

// SendFriendFile 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendFriendFile(friendID, file string, deleteFile, active, recallInteraction bool) (string, error) {
	return sendMedia(ctx, OpSendFriendFile, friendID, file, deleteFile, active, &recallInteraction)
}

// SendChannelReply 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
// 转发框架文本时，content 应保留其中的 \uXXXX。
func (ctx *RobotContext) SendChannelReply(channelID, quotedMessageID, content, image string, active bool) (string, error) {
	messageID, eventID := activeIDs(ctx, active)
	return ctx.Call(OpSendChannelReply, channelID, quotedMessageID, content, image, messageID, eventID)
}

// SendGroupReply 发送群引用消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendGroupReply(groupID, quotedMessageID, content, image string, deleteImage, active bool) (string, error) {
	return sendReply(ctx, OpSendGroupReply, groupID, quotedMessageID, content, image, deleteImage, active, nil)
}

// SendFriendReply 发送好友引用消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendFriendReply(friendID, quotedMessageID, content, image string, deleteImage, active, recallInteraction bool) (string, error) {
	return sendReply(ctx, OpSendFriendReply, friendID, quotedMessageID, content, image, deleteImage, active, &recallInteraction)
}

// SendChannelCustom 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
// 转发已有的消息 JSON 时，保留原 JSON 及其中的转义。
func (ctx *RobotContext) SendChannelCustom(channelID, rawJSON string, active bool) (string, error) {
	messageID, eventID := activeIDs(ctx, active)
	return ctx.Call(OpSendChannelCustom, channelID, rawJSON, messageID, eventID)
}

// SendChannelTextCard 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendChannelTextCard(channelID, title, preview, content, imageURL string, active bool) (string, error) {
	return sendCard(ctx, OpSendChannelTextCard, channelID, []string{title, preview, content, imageURL}, active, nil)
}

// SendGroupTextCard 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendGroupTextCard(groupID, preview, content string, active bool) (string, error) {
	return sendCard(ctx, OpSendGroupTextCard, groupID, []string{preview, content}, active, nil)
}

// SendFriendTextCard 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendFriendTextCard(friendID, preview, content string, active, recallInteraction bool) (string, error) {
	return sendCard(ctx, OpSendFriendTextCard, friendID, []string{preview, content}, active, &recallInteraction)
}

// SendChannelLargeCard 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendChannelLargeCard(channelID, title, subtitle, preview, imageURL, jumpURL string, active bool) (string, error) {
	return sendCard(ctx, OpSendChannelLargeCard, channelID, []string{title, subtitle, preview, imageURL, jumpURL}, active, nil)
}

// SendGroupLargeCard 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendGroupLargeCard(groupID, title, subtitle, preview, imageURL, jumpURL string, active bool) (string, error) {
	return sendCard(ctx, OpSendGroupLargeCard, groupID, []string{title, subtitle, preview, imageURL, jumpURL}, active, nil)
}

// SendAdaptiveLargeCard 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendAdaptiveLargeCard(sourceID, title, subtitle, preview, imageURL, jumpURL string, active bool) (string, error) {
	return sendCard(ctx, OpSendAdaptiveLargeCard, sourceID, []string{title, subtitle, preview, imageURL, jumpURL}, active, nil)
}

// SendFriendLargeCard 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendFriendLargeCard(friendID, title, subtitle, preview, imageURL, jumpURL string, active, recallInteraction bool) (string, error) {
	return sendCard(ctx, OpSendFriendLargeCard, friendID, []string{title, subtitle, preview, imageURL, jumpURL}, active, &recallInteraction)
}

// SendGroupThumbnailCard 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendGroupThumbnailCard(groupID, title, subtitle, preview, imageURL, jumpURL string, active bool) (string, error) {
	return sendCard(ctx, OpSendGroupThumbnailCard, groupID, []string{title, subtitle, preview, imageURL, jumpURL}, active, nil)
}

// SendChannelThumbnailCard 向子频道发送缩略图卡片。active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendChannelThumbnailCard(subChannelID, title, subtitle, preview, imageURL, jumpURL string, active bool) (string, error) {
	return sendCard(ctx, OpSendChannelThumbnailCard, subChannelID, []string{title, subtitle, preview, imageURL, jumpURL}, active, nil)
}

// SendFriendThumbnailCard 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendFriendThumbnailCard(friendID, title, subtitle, preview, imageURL, jumpURL string, active, recallInteraction bool) (string, error) {
	return sendCard(ctx, OpSendFriendThumbnailCard, friendID, []string{title, subtitle, preview, imageURL, jumpURL}, active, &recallInteraction)
}

// SendGroupMarkdown 向群发送 Markdown 消息。active 为 true 时使用主动消息模式。
// 在 message.Native 中用 ![#宽px #高px](图片地址) 指定图片的显示宽高。
func (ctx *RobotContext) SendGroupMarkdown(groupID string, message MarkdownMessage, active bool) (string, error) {
	return ctx.Call(OpSendGroupMarkdown, markdownArgs(ctx, groupID, message, active, nil)...)
}

// SendChannelMarkdown 向子频道发送 Markdown 消息。active 为 true 时使用主动消息模式。
// 在 message.Native 中用 ![#宽px #高px](图片地址) 指定图片的显示宽高。
func (ctx *RobotContext) SendChannelMarkdown(channelID string, message MarkdownMessage, active bool) (string, error) {
	return ctx.Call(OpSendChannelMarkdown, markdownArgs(ctx, channelID, message, active, nil)...)
}

// SendFriendMarkdown 向好友发送 Markdown 消息。active 为 true 时使用主动消息模式。
// 在 message.Native 中用 ![#宽px #高px](图片地址) 指定图片的显示宽高。
func (ctx *RobotContext) SendFriendMarkdown(friendID string, message MarkdownMessage, active, recallInteraction bool) (string, error) {
	return ctx.Call(OpSendFriendMarkdown, markdownArgs(ctx, friendID, message, active, &recallInteraction)...)
}

// SendFriendMarkdownEx 向好友发送 Markdown 内容。keyboardJSON 可为空。
// 在 content 中用 ![#宽px #高px](图片地址) 指定图片的显示宽高。
// 转发时保留 content 中的 \uXXXX 和 keyboardJSON 中的 JSON 转义。
// active 为 true 时使用主动发送，recallInteraction 控制是否使用互动召回。
// 框架返回消息 ID 或失败原因，Go 的 error 表示调用失败。
func (ctx *RobotContext) SendFriendMarkdownEx(friendID, content, keyboardJSON string, active, recallInteraction bool) (string, error) {
	messageID, eventID := activeIDs(ctx, active)
	return ctx.Call(OpSendFriendMarkdownEx, friendID, content, keyboardJSON, messageID, eventID, easyLanguageBoolText(recallInteraction))
}

// SendGroupMarkdownEx 向群发送 Markdown 内容。keyboardJSON 可为空。
// 自定义按钮使用 [BuildKeyboard] 的返回值填入 keyboardJSON。
// 在 content 中用 ![#宽px #高px](图片地址) 指定图片的显示宽高。
// 转发时保留 content 中的 \uXXXX 和 keyboardJSON 中的 JSON 转义。
// active 为 true 时使用主动发送。框架返回消息 ID 或失败原因。
// 消息 ID 可能以 !! 结尾，按原样保留。error 表示 IPC 调用失败。
func (ctx *RobotContext) SendGroupMarkdownEx(groupID, content, keyboardJSON string, active bool) (string, error) {
	messageID, eventID := activeIDs(ctx, active)
	return ctx.Call(OpSendGroupMarkdownEx, groupID, content, keyboardJSON, messageID, eventID)
}

// SendChannelMarkdownEx 向子频道发送 Markdown 内容。keyboardJSON 可为空。
// 在 content 中用 ![#宽px #高px](图片地址) 指定图片的显示宽高。
// 转发时保留 content 中的 \uXXXX 和 keyboardJSON 中的 JSON 转义。
// active 为 true 时使用主动发送。框架返回消息 ID 或失败原因。
func (ctx *RobotContext) SendChannelMarkdownEx(channelID, content, keyboardJSON string, active bool) (string, error) {
	messageID, eventID := activeIDs(ctx, active)
	return ctx.Call(OpSendChannelMarkdownEx, channelID, content, keyboardJSON, messageID, eventID)
}

// SendGroupButton 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendGroupButton(groupID, keyboardID string, active bool) (string, error) {
	return sendCard(ctx, OpSendGroupButton, groupID, []string{keyboardID}, active, nil)
}

// SendFriendButton 发送对应类型的 Bee 消息；active 为 true 时使用主动消息模式。
func (ctx *RobotContext) SendFriendButton(friendID, keyboardID string, active, recallInteraction bool) (string, error) {
	return sendCard(ctx, OpSendFriendButton, friendID, []string{keyboardID}, active, &recallInteraction)
}

// ==================== helpers.go ====================
// ImageDownloadURL 从 Bee 图片消息代码中提取下载地址。
func ImageDownloadURL(message string) string {
	start := strings.Index(message, ",url=")
	if start < 0 {
		return ""
	}
	rest := message[start+5:]
	end := strings.IndexByte(rest, ']')
	if end < 0 {
		return ""
	}
	return rest[:end]
}

type keyboard struct {
	Content keyboardContent `json:"content"`
}
type keyboardContent struct {
	BotAppID string        `json:"bot_appid,omitempty"`
	Rows     []keyboardRow `json:"rows"`
}
type keyboardRow struct {
	Buttons []keyboardButton `json:"buttons"`
}
type keyboardButton struct {
	ID         string         `json:"id"`
	RenderData keyboardRender `json:"render_data"`
	Action     keyboardAction `json:"action"`
	GroupID    string         `json:"group_id,omitempty"`
}
type keyboardRender struct {
	Label        string `json:"label"`
	VisitedLabel string `json:"visited_label"`
	Style        int    `json:"style"`
}
type keyboardAction struct {
	Type                 int                `json:"type"`
	Permission           keyboardPermission `json:"permission"`
	Data                 string             `json:"data"`
	Reply                bool               `json:"reply,omitempty"`
	Enter                bool               `json:"enter"`
	Anchor               int                `json:"anchor,omitempty"`
	ClickLimit           int                `json:"click_limit,omitempty"`
	AtBotShowChannelList bool               `json:"at_bot_show_channel_list,omitempty"`
	UnsupportTips        string             `json:"unsupport_tips,omitempty"`
	Modal                *ButtonModal       `json:"modal,omitempty"`
}
type keyboardPermission struct {
	Type           int      `json:"type"`
	SpecifyUserIDs []string `json:"specify_user_ids,omitempty"`
	SpecifyRoleIDs []string `json:"specify_role_ids,omitempty"`
}

// BuildKeyboard 生成 Markdown 按钮 JSON。botAppID 为空时省略 bot_appid 字段。
// 将生成的 JSON 传给 Send*MarkdownEx 的 keyboardJSON 或 MarkdownMessage.KeyboardJSON。
// 按钮文案和数据中已有的 \uXXXX 应原样传入，JSON 转义由此函数处理。
func BuildKeyboard(botAppID string, rows [][]Button) (string, error) {
	if len(rows) > 5 {
		return "", errors.New("按钮最多 5 行")
	}
	result := keyboard{Content: keyboardContent{BotAppID: botAppID}}
	usedIDs := make(map[string]struct{})
	for rowIndex, row := range rows {
		if len(row) > 10 {
			return "", fmt.Errorf("第 %d 行按钮超过 10 个", rowIndex+1)
		}
		outRow := keyboardRow{}
		for columnIndex, button := range row {
			id := button.ID
			if id == "" {
				id = fmt.Sprintf("%d_%d", rowIndex, columnIndex)
			}
			if _, exists := usedIDs[id]; exists {
				return "", fmt.Errorf("按钮 ID %q 重复", id)
			}
			usedIDs[id] = struct{}{}
			label := button.Label
			if label == "" {
				label = "按钮"
			}
			visitedLabel := button.VisitedLabel
			if visitedLabel == "" {
				visitedLabel = "按钮"
			}
			data := button.Data
			if data == "" {
				data = "你好"
			}
			outRow.Buttons = append(outRow.Buttons, keyboardButton{
				ID:         id,
				GroupID:    button.GroupID,
				RenderData: keyboardRender{Label: label, VisitedLabel: visitedLabel, Style: button.Style},
				Action: keyboardAction{
					Type:                 button.Type,
					Permission:           keyboardPermission{Type: button.Permission, SpecifyUserIDs: button.UserIDs, SpecifyRoleIDs: button.RoleIDs},
					Data:                 data,
					Reply:                button.Reply,
					Enter:                button.Enter,
					Anchor:               button.Anchor,
					ClickLimit:           button.ClickLimit,
					AtBotShowChannelList: button.AtBotShowChannelList,
					UnsupportTips:        button.UnsupportTips,
					Modal:                button.Modal,
				},
			})
		}
		result.Content.Rows = append(result.Content.Rows, outRow)
	}
	data, err := json.Marshal(result)
	return string(data), err
}

// ==================== sdk.go ====================
// BeeSeparator 是 Bee 框架命令协议使用的字段分隔符。
const BeeSeparator = "%@#bee#@%"

const (
	// MessageIgnore 与 MessageContinue 都是 0，是原 Bee SDK 中的语义别名。
	MessageIgnore = 0
	// MessageContinue 表示消息处理完成后继续投递给后续插件。
	MessageContinue = 0
	// MessageIntercept 表示拦截消息，不再投递给后续插件。
	MessageIntercept = 1
)

// PluginInfo 描述 Bee 插件在初始化时返回给框架的元数据。
type PluginInfo struct {
	Name        string
	Author      string
	Version     string
	Description string
}

// MarshalJSON 使用 Bee 原 SDK 初始化协议要求的字段名。
func (info PluginInfo) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Name   string `json:"name"`
		Author string `json:"author"`
		Ver    string `json:"ver"`
		Text   string `json:"text"`
	}{info.Name, info.Author, info.Version, info.Description})
}

// PluginInitialization 保存 Bee 初始化时传入的全局上下文信息。
type PluginInitialization struct {
	APIText  string
	PluginID string
}

var beePluginInit struct {
	sync.Mutex
	done bool
	info PluginInitialization
}

func parseBeePluginInitialization(robotJSON string) (PluginInitialization, error) {
	var ctx RobotContext
	if err := json.Unmarshal([]byte(robotJSON), &ctx); err != nil {
		return PluginInitialization{}, fmt.Errorf("解析 Bee 初始化上下文: %w", err)
	}
	return PluginInitialization{APIText: ctx.APIText, PluginID: ctx.PluginID}, nil
}

func rememberBeePluginInitialization(robotJSON string) error {
	info, err := parseBeePluginInitialization(robotJSON)
	if err != nil {
		return err
	}
	beePluginInit.Lock()
	beePluginInit.info = info
	beePluginInit.Unlock()
	return nil
}

// InitializeBeePlugin 按 Bee 初始化协议解析机器人上下文并返回插件信息 JSON。
// 与易语言 SDK 的“置全局初始化”一致，此函数只在第一次调用时生效；后续调用返回空字符串。
func InitializeBeePlugin(robotJSON string, info PluginInfo) (string, error) {
	beePluginInit.Lock()
	defer beePluginInit.Unlock()
	if beePluginInit.done {
		return "", nil
	}
	initialization, err := parseBeePluginInitialization(robotJSON)
	if err != nil {
		return "", err
	}
	out, err := json.Marshal(info)
	if err != nil {
		return "", err
	}
	beePluginInit.info = initialization
	beePluginInit.done = true
	return string(out), nil
}

// BeePluginInitialization 返回从 Bee 初始化上下文保存的 api 和 plugin_id。
func BeePluginInitialization() PluginInitialization {
	beePluginInit.Lock()
	defer beePluginInit.Unlock()
	return beePluginInit.info
}

func resetBeePluginInitializationForTest() {
	beePluginInit.Lock()
	defer beePluginInit.Unlock()
	beePluginInit.done = false
	beePluginInit.info = PluginInitialization{}
}

// RobotContext 保存框架随事件传入的机器人上下文。
// 发送框架返回的文本时保留其中已有的 \uXXXX。详见 [RobotContext.Call]。
type RobotContext struct {
	APIText   string       `json:"api"`
	transport APITransport `json:"-"`
	robotJSON string
	Message   string          `json:"msg"`
	MessageID string          `json:"msg_id"`
	ChannelID string          `json:"channel_id"`
	GuildID   string          `json:"guild_id"`
	FromID    string          `json:"form_id"`
	RobotID   string          `json:"robot_id"`
	PluginID  string          `json:"plugin_id"`
	EventID   string          `json:"event_id"`
	Raw       json.RawMessage `json:"raw"`
}

// UnmarshalJSON 兼容 Bee 机器人上下文中 api 字段的字符串和数字两种形态。
func (ctx *RobotContext) UnmarshalJSON(data []byte) error {
	var raw struct {
		API       json.RawMessage `json:"api"`
		Message   string          `json:"msg"`
		MessageID string          `json:"msg_id"`
		ChannelID string          `json:"channel_id"`
		GuildID   string          `json:"guild_id"`
		FromID    string          `json:"form_id"`
		RobotID   string          `json:"robot_id"`
		PluginID  string          `json:"plugin_id"`
		EventID   string          `json:"event_id"`
		Raw       json.RawMessage `json:"raw"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	apiText, err := jsonRawScalarText(raw.API)
	if err != nil {
		return fmt.Errorf("api: %w", err)
	}
	*ctx = RobotContext{
		APIText:   apiText,
		robotJSON: string(data),
		Message:   raw.Message,
		MessageID: raw.MessageID,
		ChannelID: raw.ChannelID,
		GuildID:   raw.GuildID,
		FromID:    raw.FromID,
		RobotID:   raw.RobotID,
		PluginID:  raw.PluginID,
		EventID:   raw.EventID,
		Raw:       raw.Raw,
	}
	return nil
}

func jsonRawScalarText(raw json.RawMessage) (string, error) {
	value := strings.TrimSpace(string(raw))
	if value == "" || value == "null" {
		return "", nil
	}
	if strings.HasPrefix(value, `"`) {
		var text string
		if err := json.Unmarshal(raw, &text); err != nil {
			return "", err
		}
		return text, nil
	}
	var number json.Number
	if err := json.Unmarshal(raw, &number); err != nil {
		return "", err
	}
	return number.String(), nil
}

// BeeAPI 是面向插件开发者的简化 SDK 入口。
// 它保存了创建时的回调上下文快照。依赖 msg_id、event_id 等当前上下文的操作不能跨回调复用；
// 输出日志、取框架信息等不依赖消息或事件上下文的框架级操作可以复用有效对象。
type BeeAPI struct {
	ctx *RobotContext
}

// MessageTarget 是已经绑定消息目标的快捷发送器。
// 转发框架文本时，正文和卡片文案中的 \uXXXX 都应原样传入。
type MessageTarget struct {
	ctx      *RobotContext
	targetID string
	kind     int
}

const (
	targetFriend = iota
	targetGroup
	targetChannel
	targetChannelDM
)

// NewBeeAPI 根据当前 Bee 回调传入的最新机器人 JSON 创建简化 SDK 入口。
// 消息回复、撤回、按钮响应等上下文相关操作应在每次回调中重新创建，
// 确保 msg_id、event_id 等数据属于当前回调。
func NewBeeAPI(robotJSON string) (*BeeAPI, error) {
	ctx, err := ParseRobotContext(robotJSON)
	if err != nil {
		return nil, err
	}
	return &BeeAPI{ctx: ctx}, nil
}

// Log 向 Bee 框架输出日志。
func (api *BeeAPI) Log(content string) error {
	return api.ctx.Log(content)
}

// GetAppDataDir 返回当前插件的应用数据目录。
// 生产环境中 Worker 固定释放并运行于“Bee框架根目录\plugin_data\插件名称\”，
// 因此使用 Worker 可执行文件所在目录，避免受到进程当前工作目录变化的影响。
func (api *BeeAPI) GetAppDataDir() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("获取插件应用数据目录: %w", err)
	}
	executable, err = filepath.Abs(executable)
	if err != nil {
		return "", fmt.Errorf("规范化插件应用数据目录: %w", err)
	}
	return filepath.Clean(filepath.Dir(executable)), nil
}

// EventID 返回当前回调的事件 ID，按钮响应等上下文相关 API 会使用。
func (api *BeeAPI) EventID() string {
	if api == nil || api.ctx == nil {
		return ""
	}
	return api.ctx.EventID
}

// RespondButton 使用当前回调的 event_id 应答按钮点击，responseType 为 0 时确认成功。
// 使用本次点击创建的 BeeAPI。框架应答文本和 IPC 错误分别返回，聊天回复需另行发送。
// 基于用户原消息回复时，从 button_data 取出原消息 ID，填入当前 RobotContext 副本的 MessageID。
// 清空副本的 EventID，以 active=false 发送。发送回执和回调中的卡片消息 ID 都属于插件发出的卡片。
// 应答后继续发按钮卡片时，将副本的 MessageID 清空，EventID 设为本次点击 ID，以 active=false 发送。
// 每轮点击都从本次回调获取新的事件 ID。
// 需要使用外层文本中的点击事件 ID 时，调用 [RobotContext.RespondButton]。
func (api *BeeAPI) RespondButton(responseType int) (string, error) {
	if api == nil || api.ctx == nil || api.ctx.EventID == "" {
		return "", errors.New("当前回调缺少 event_id，无法响应按钮事件")
	}
	return api.ctx.RespondButton(api.ctx.EventID, responseType)
}

// Friend 绑定好友 ID，之后可直接调用 SendText、SendImage 等方法。
func (api *BeeAPI) Friend(friendID string) *MessageTarget {
	return &MessageTarget{ctx: api.ctx, targetID: friendID, kind: targetFriend}
}

// Group 绑定群 ID，之后可直接调用 SendText、SendImage 等方法。
func (api *BeeAPI) Group(groupID string) *MessageTarget {
	return &MessageTarget{ctx: api.ctx, targetID: groupID, kind: targetGroup}
}

// Channel 绑定子频道 ID，之后可直接调用 SendText、SendImage 等方法。
func (api *BeeAPI) Channel(channelID string) *MessageTarget {
	return &MessageTarget{ctx: api.ctx, targetID: channelID, kind: targetChannel}
}

// ChannelDM 绑定频道 ID，用于发送频道私信。
func (api *BeeAPI) ChannelDM(guildID string) *MessageTarget {
	return &MessageTarget{ctx: api.ctx, targetID: guildID, kind: targetChannelDM}
}

// At 通过当前 Bee 回调上下文生成艾特指定用户的文本代码。
func (api *BeeAPI) At(userID string) (string, error) {
	return api.ctx.At(userID)
}

// AtEveryone 通过当前 Bee 回调上下文生成艾特全体成员的文本代码。
func (api *BeeAPI) AtEveryone() (string, error) {
	return api.ctx.AtEveryone()
}

// InlineCommandInputText 通过当前 Bee 回调上下文生成聊天框输入指令。
func (api *BeeAPI) InlineCommandInputText(label, command string) (string, error) {
	return api.ctx.InlineCommandInputText(label, command)
}

// InlineCommand 通过当前 Bee 回调上下文生成直接发送指令。
func (api *BeeAPI) InlineCommand(label, command string) (string, error) {
	return api.ctx.InlineCommand(label, command)
}

// MentionedUserID 通过当前 Bee 回调上下文获取消息中的被艾特人 ID。
func (api *BeeAPI) MentionedUserID(content string) (string, error) {
	return api.ctx.MentionedUserID(content)
}

// IsQuotedMessage 根据创建 BeeAPI 时传入的回调原文判断消息是否为引用回复。
func (api *BeeAPI) IsQuotedMessage() (bool, error) {
	return api.ctx.IsQuotedMessage()
}

// QuotedMessageContent 根据创建 BeeAPI 时传入的回调原文获取被引用消息的原内容。
func (api *BeeAPI) QuotedMessageContent() (string, error) {
	return api.ctx.QuotedMessageContent()
}

// TextImage 生成可用于消息内容的图片文本代码。
func (api *BeeAPI) TextImage(pathOrURL string) (string, error) {
	return api.ctx.TextImage(pathOrURL)
}

// GetGroupMessageSenderIdentity 返回当前群消息发送人身份：0 群成员，1 管理员，2 群主。
// 调用或解析失败时返回 -1 和错误。
func (api *BeeAPI) GetGroupMessageSenderIdentity() (int, error) {
	return api.ctx.GetGroupMessageSenderIdentity()
}

// IsGuildOwner 判断指定用户是否为频道主。
func (api *BeeAPI) IsGuildOwner(guildID, userID string) (bool, error) {
	return api.ctx.IsGuildOwner(guildID, userID)
}

// MuteMember 设置频道成员禁言秒数，传 0 表示解除禁言。
func (api *BeeAPI) MuteMember(guildID, userID string, seconds int) error {
	return api.ctx.MuteGuildMember(guildID, userID, seconds)
}

// MuteAll 设置频道全员禁言秒数，传 0 表示关闭全员禁言。
func (api *BeeAPI) MuteAll(guildID string, seconds int) error {
	return api.ctx.MuteGuild(guildID, seconds)
}

// GetUserNickname 获取 QQ 或用户 ID 对应的昵称，失败时框架返回空字符串。
func (api *BeeAPI) GetUserNickname(userIDOrQQ string) (string, error) {
	return api.ctx.GetUserNickname(userIDOrQQ)
}

// GetUserBasicInfo 获取指定好友的基本信息。
func (api *BeeAPI) GetUserBasicInfo(userID string) (UserBasicInfo, error) {
	return api.ctx.GetUserBasicInfo(userID)
}

// SendFriendMarkdownEx 向好友发送 Markdown 内容，可携带按钮或使用互动召回。
// keyboardJSON 可传 [BuildKeyboard] 的返回值，无按钮时传空字符串。
// 在 content 中用 ![#宽px #高px](图片地址) 指定图片的显示宽高。
// 转发时保留 content 中的 \uXXXX 和 keyboardJSON 中的 JSON 转义。
func (api *BeeAPI) SendFriendMarkdownEx(friendID, content, keyboardJSON string, active, recallInteraction bool) (string, error) {
	return api.ctx.SendFriendMarkdownEx(friendID, content, keyboardJSON, active, recallInteraction)
}

// SendGroupMarkdownEx 向群发送 Markdown 内容，可携带按钮。
// keyboardJSON 可传 [BuildKeyboard] 的返回值，active 为 false 时沿用本次回调上下文。
// 框架返回消息 ID 或失败原因。消息 ID 可能以 !! 结尾，按原样保留。
// 在 content 中用 ![#宽px #高px](图片地址) 指定图片的显示宽高。
// 转发时保留 content 中的 \uXXXX 和 keyboardJSON 中的 JSON 转义。
func (api *BeeAPI) SendGroupMarkdownEx(groupID, content, keyboardJSON string, active bool) (string, error) {
	return api.ctx.SendGroupMarkdownEx(groupID, content, keyboardJSON, active)
}

// SendChannelMarkdownEx 向子频道发送 Markdown 内容，可携带按钮。
// 在 content 中用 ![#宽px #高px](图片地址) 指定图片的显示宽高。
// 转发时保留 content 中的 \uXXXX 和 keyboardJSON 中的 JSON 转义。
func (api *BeeAPI) SendChannelMarkdownEx(channelID, content, keyboardJSON string, active bool) (string, error) {
	return api.ctx.SendChannelMarkdownEx(channelID, content, keyboardJSON, active)
}

// GetRobotShareLink 返回机器人分享链接，用于邀请用户添加机器人为好友。
func (api *BeeAPI) GetRobotShareLink() (string, error) {
	return api.ctx.GetRobotShareLink()
}

// GetGroupBasicInfo 返回群聊基本信息。
func (api *BeeAPI) GetGroupBasicInfo(groupID string) (GroupBasicInfo, error) {
	return api.ctx.GetGroupBasicInfo(groupID)
}

// GetRobotGroupStatus 返回机器人在指定群内的状态。
func (api *BeeAPI) GetRobotGroupStatus(groupID string) (RobotGroupStatus, error) {
	return api.ctx.GetRobotGroupStatus(groupID)
}

// ListGroupJoinRequests 返回指定群的入群申请列表；需管理员身份调用。
func (api *BeeAPI) ListGroupJoinRequests(groupID string) ([]GroupJoinRequest, error) {
	return api.ctx.ListGroupJoinRequests(groupID)
}

// HandleGroupJoinRequest 处理入群请求；action 为 0 表示同意，1 表示拒绝。
func (api *BeeAPI) HandleGroupJoinRequest(groupID, userID, requestID string, action int, rejectReason string, blockUser bool) error {
	return api.ctx.HandleGroupJoinRequest(groupID, userID, requestID, action, rejectReason, blockUser)
}

// GetGroupMuteInfo 返回指定群的禁言状态；需管理员身份调用。
func (api *BeeAPI) GetGroupMuteInfo(groupID string) (GroupMuteInfo, error) {
	return api.ctx.GetGroupMuteInfo(groupID)
}

// GetGroupMuteInfoEx 返回指定群内被禁言成员的详细列表；需管理员身份调用。
func (api *BeeAPI) GetGroupMuteInfoEx(groupID string) ([]GroupMuteMemberInfoEx, error) {
	return api.ctx.GetGroupMuteInfoEx(groupID)
}

// IsGroupMemberMuted 查询指定群成员是否被禁言；需管理员身份调用。
func (api *BeeAPI) IsGroupMemberMuted(groupID, userID string) (bool, error) {
	return api.ctx.IsGroupMemberMuted(groupID, userID)
}

// IsGroupMuted 查询指定群是否开启全员禁言；需管理员身份调用。
func (api *BeeAPI) IsGroupMuted(groupID string) (bool, error) {
	return api.ctx.IsGroupMuted(groupID)
}

// MuteGroupMembers 设置群成员禁言秒数，传 0 表示解除禁言；userIDs 支持用换行分隔多个用户。
func (api *BeeAPI) MuteGroupMembers(groupID, userIDs string, seconds int) error {
	return api.ctx.MuteGroupMembers(groupID, userIDs, seconds)
}

// KickGroupMembers 将成员移出群聊；userIDs 用 # 分隔，单次最多 20 个。
// blockUser 为 true 时不再接收这些成员的加群申请，通常传 false；成功返回空文本。
func (api *BeeAPI) KickGroupMembers(groupID, userIDs string, blockUser bool) (string, error) {
	return api.ctx.KickGroupMembers(groupID, userIDs, blockUser)
}

// IsGroupManagement 查询机器人是否为指定群的管理员或群主。
func (api *BeeAPI) IsGroupManagement(groupID string) (bool, error) {
	return api.ctx.IsGroupManagement(groupID)
}

// ListGroupAutoApprovalStrategies 查询当前机器人的入群自动审批策略列表，按创建时间倒序。
func (api *BeeAPI) ListGroupAutoApprovalStrategies() ([]GroupAutoApprovalStrategy, error) {
	return api.ctx.ListGroupAutoApprovalStrategies()
}

// CreateGroupAutoApprovalStrategy 创建入群自动审批策略，成功返回策略 ID。
func (api *BeeAPI) CreateGroupAutoApprovalStrategy(groupOpenIDs, groupIDs string, enabled bool, expireAt, remark string) (string, error) {
	return api.ctx.CreateGroupAutoApprovalStrategy(groupOpenIDs, groupIDs, enabled, expireAt, remark)
}

// UpdateGroupAutoApprovalStrategy 修改入群自动审批策略，成功返回过期时间。
func (api *BeeAPI) UpdateGroupAutoApprovalStrategy(strategyID string, editType int, groupOpenIDs, groupIDs string, enabled bool, expireAt, remark string) (string, error) {
	return api.ctx.UpdateGroupAutoApprovalStrategy(strategyID, editType, groupOpenIDs, groupIDs, enabled, expireAt, remark)
}

// DeleteGroupAutoApprovalStrategy 删除入群自动审批策略。
func (api *BeeAPI) DeleteGroupAutoApprovalStrategy(strategyID string) error {
	return api.ctx.DeleteGroupAutoApprovalStrategy(strategyID)
}

// ExecuteGroupAutoApprovalStrategy 对策略关联的全部群执行自动审批。
func (api *BeeAPI) ExecuteGroupAutoApprovalStrategy(strategyID string) error {
	return api.ctx.ExecuteGroupAutoApprovalStrategy(strategyID)
}

// EditGroupAutoApprovalStrategyWhitelist 编辑策略白名单，成功返回更新时间。
func (api *BeeAPI) EditGroupAutoApprovalStrategyWhitelist(strategyID string, editType int, qq string) (string, error) {
	return api.ctx.EditGroupAutoApprovalStrategyWhitelist(strategyID, editType, qq)
}

// GetGlobalCustomMenu 查询全局自定义菜单配置，返回 JSON 字符串。
func (api *BeeAPI) GetGlobalCustomMenu() (string, error) {
	return api.ctx.GetGlobalCustomMenu()
}

// EditGlobalCustomMenu 编辑全局自定义菜单；menuJSON 为空表示删除菜单。
func (api *BeeAPI) EditGlobalCustomMenu(menuJSON string) error {
	return api.ctx.EditGlobalCustomMenu(menuJSON)
}

// ListCommandPanels 根据场景查询指令面板列表，返回 JSON 字符串。
func (api *BeeAPI) ListCommandPanels(scene int) (string, error) {
	return api.ctx.ListCommandPanels(scene)
}

// GetCommandPanel 查询指令面板详细，返回 JSON 字符串。
func (api *BeeAPI) GetCommandPanel(panelID string) (string, error) {
	return api.ctx.GetCommandPanel(panelID)
}

// CreateCommandPanel 创建指令面板，成功返回面板 ID。
func (api *BeeAPI) CreateCommandPanel(scene, targetType int, panelConfigJSON, userIDs, groupOpenIDs string) (string, error) {
	return api.ctx.CreateCommandPanel(scene, targetType, panelConfigJSON, userIDs, groupOpenIDs)
}

// UpdateCommandPanel 修改指定指令面板配置，成功返回本次修改的版本号。
func (api *BeeAPI) UpdateCommandPanel(panelID, panelConfigJSON string) (string, error) {
	return api.ctx.UpdateCommandPanel(panelID, panelConfigJSON)
}

// DeleteCommandPanel 删除指定指令面板。
func (api *BeeAPI) DeleteCommandPanel(panelID string) error {
	return api.ctx.DeleteCommandPanel(panelID)
}

// EditCommandPanelTargets 对指定指令面板关联的用户或群进行添加或删除操作。
func (api *BeeAPI) EditCommandPanelTargets(panelID string, editType int, userIDs, groupOpenIDs string) error {
	return api.ctx.EditCommandPanelTargets(panelID, editType, userIDs, groupOpenIDs)
}

// ParseMention 判断消息是否艾特当前机器人，并返回移除艾特代码后的消息内容。
func (api *BeeAPI) ParseMention(content string) (bool, string, error) {
	robotID, err := api.ctx.GetRobotID()
	if err != nil {
		return false, content, err
	}
	mention, err := api.ctx.At(robotID)
	if err != nil {
		return false, content, err
	}
	if mention == "" || !strings.Contains(content, mention) {
		return false, strings.TrimSpace(content), nil
	}
	return true, strings.TrimSpace(strings.ReplaceAll(content, mention, "")), nil
}

// SendText 发送纯文本消息，默认使用当前消息进行被动回复。
// 在群消息回调中可调用 bee.Friend(userID).SendText 私聊回复发送者。发送者须与机器人为好友。
// 框架返回的正文应原样传给 content，保留其中的 \uXXXX。
func (target *MessageTarget) SendText(content string) (string, error) {
	switch target.kind {
	case targetFriend:
		return target.ctx.SendFriendMessage(target.targetID, content, "", false, false, false)
	case targetGroup:
		return target.ctx.SendGroupMessage(target.targetID, content, "", false, false)
	case targetChannelDM:
		return target.ctx.SendChannelDM(target.targetID, content, "", false, false)
	default:
		return target.ctx.SendChannelMessage(target.targetID, content, "", false, false)
	}
}

// SendImage 发送图片消息，可同时携带文字。
// 框架返回的文字应原样传给 content，保留其中的 \uXXXX。
func (target *MessageTarget) SendImage(content, image string) (string, error) {
	switch target.kind {
	case targetFriend:
		return target.ctx.SendFriendMessage(target.targetID, content, image, false, false, false)
	case targetGroup:
		return target.ctx.SendGroupMessage(target.targetID, content, image, false, false)
	case targetChannelDM:
		return target.ctx.SendChannelDM(target.targetID, content, image, false, false)
	default:
		return target.ctx.SendChannelMessage(target.targetID, content, image, false, false)
	}
}

// SendActiveText 主动发送纯文本消息；主动消息受平台频率和次数限制。
// 框架返回的正文应原样传给 content，保留其中的 \uXXXX。
func (target *MessageTarget) SendActiveText(content string) (string, error) {
	switch target.kind {
	case targetFriend:
		return target.ctx.SendFriendMessage(target.targetID, content, "", false, true, false)
	case targetGroup:
		return target.ctx.SendGroupMessage(target.targetID, content, "", false, true)
	case targetChannelDM:
		return target.ctx.SendChannelDM(target.targetID, content, "", false, true)
	default:
		return target.ctx.SendChannelMessage(target.targetID, content, "", false, true)
	}
}

// SendTextCard 发送频道文字卡片消息；仅用于 Channel 目标。
func (target *MessageTarget) SendTextCard(title, preview, content, imageURL string) (string, error) {
	return target.ctx.SendChannelTextCard(target.targetID, title, preview, content, imageURL, false)
}

// SendCustom 发送频道自定义 JSON 消息；仅用于 Channel 目标。
// 转发已有的消息 JSON 时，保留原 JSON 及其中的转义。
func (target *MessageTarget) SendCustom(rawJSON string) (string, error) {
	return target.ctx.SendChannelCustom(target.targetID, rawJSON, false)
}

// SendLargeCard 发送频道大图卡片消息；仅用于 Channel 目标。
func (target *MessageTarget) SendLargeCard(title, subtitle, preview, imageURL, jumpURL string) (string, error) {
	return target.ctx.SendChannelLargeCard(target.targetID, title, subtitle, preview, imageURL, jumpURL, false)
}

// Reply 发送引用消息，按当前目标自动选择频道、群或好友引用接口。
// 框架返回的正文应原样传给 content，保留其中的 \uXXXX。
func (target *MessageTarget) Reply(messageID, content, image string) (string, error) {
	switch target.kind {
	case targetFriend:
		return target.ctx.SendFriendReply(target.targetID, messageID, content, image, false, false, false)
	case targetGroup:
		return target.ctx.SendGroupReply(target.targetID, messageID, content, image, false, false)
	default:
		return target.ctx.SendChannelReply(target.targetID, messageID, content, image, false)
	}
}

// ParseRobotContext 从 JSON 解析机器人上下文和框架 API 地址。
func ParseRobotContext(text string) (*RobotContext, error) {
	return ParseRobotContextWithTransport(text, currentAPITransport())
}

func ParseRobotContextWithTransport(text string, transport APITransport) (*RobotContext, error) {
	var ctx RobotContext
	if err := json.Unmarshal([]byte(text), &ctx); err != nil {
		return nil, fmt.Errorf("解析机器人上下文: %w", err)
	}
	if transport == nil {
		return nil, errors.New("Bee API IPC transport 未连接")
	}
	// encoding/json may omit whitespace around the value passed to UnmarshalJSON.
	ctx.robotJSON = text
	ctx.transport = transport
	return &ctx, nil
}

// MustRobotContext 解析机器人上下文，失败时触发 panic。
func MustRobotContext(text string) *RobotContext {
	ctx, err := ParseRobotContext(text)
	if err != nil {
		panic(err)
	}
	return ctx
}

func (ctx *RobotContext) command(op int, args ...string) string {
	fields := make([]string, 0, len(args)+2)
	fields = append(fields, strconv.Itoa(op))
	// 操作码 31、45、48 按原 SDK 不带 plugin_id。
	if op != OpGetRobotID && op != OpUploadImage && op != OpGetRobotAppID {
		pluginID := ctx.PluginID
		if pluginID == "" {
			pluginID = BeePluginInitialization().PluginID
		}
		fields = append(fields, pluginID)
	}
	fields = append(fields, args...)
	if beeCommandEndsWithSeparator(op) {
		fields = append(fields, "")
	}
	return strings.Join(fields, BeeSeparator)
}

// beeCommandEndsWithSeparator follows the explicit trailing #分割符 in the Easy Language calls.
func beeCommandEndsWithSeparator(op int) bool {
	switch {
	case op >= 1 && op <= 3,
		op >= 25 && op <= 28,
		op >= 33 && op <= 36,
		op == 38 || op == 39,
		op >= 41 && op <= 47,
		op >= 52 && op <= 58,
		op == 60,
		op >= 65 && op <= 97,
		op >= 103 && op <= 111:
		return true
	default:
		return false
	}
}

func (ctx *RobotContext) callWithRobotJSON(op int) (string, error) {
	if ctx == nil || ctx.robotJSON == "" {
		return "", errors.New("缺少 Bee 回调机器人上下文原文")
	}
	return ctx.callCommand(ctx.command(op, ctx.robotJSON))
}

// encodeFrameworkText 为 GBK 无法表示的字符生成 UTF-16 转义，保留已有的字面 \uXXXX。
func encodeFrameworkText(value string) string {
	var out strings.Builder
	for _, r := range value {
		text := string(r)
		encoded, _, err := transform.String(simplifiedchinese.GBK.NewEncoder(), text)
		if err == nil {
			decoded, _, decodeErr := transform.String(simplifiedchinese.GBK.NewDecoder(), encoded)
			if decodeErr == nil && decoded == text {
				out.WriteString(text)
				continue
			}
		}
		for _, unit := range utf16.Encode([]rune{r}) {
			fmt.Fprintf(&out, `\u%04X`, unit)
		}
	}
	return out.String()
}

// Call 按 Bee 协议拼接命令，通过 C 壳调用机器人上下文中的 32 位 stdcall 框架函数。
// SDK 将 GBK 无法表示的字符编码为 UTF-16 \uXXXX，例如“哈哈😄”变为“哈哈\uD83D\uDE04”。
// C 壳再将整条命令转为 GBK。返回值由 GBK 转为 UTF-8，返回内存归框架所有。
//
// 转发框架返回的混合文本（如 \uD83D\uDE04你好）时，原样传入内容。
// Bee 会在处理消息时解析已有的 \uXXXX，手动反转义或增加反斜杠可能导致乱码。
func (ctx *RobotContext) Call(op int, args ...string) (string, error) {
	if ctx == nil {
		return "", errors.New("无有效 Bee API IPC transport")
	}
	return ctx.callCommand(encodeFrameworkText(ctx.command(op, args...)))
}

func (ctx *RobotContext) callCommand(command string) (string, error) {
	if ctx.transport == nil {
		return "", errors.New("无有效 Bee API IPC transport")
	}
	result, err := ctx.transport.Call([]byte(command))
	return string(result), err
}

// CallBool 调用框架 API，并按该操作码的协议处理逻辑返回值。
func (ctx *RobotContext) CallBool(op int, args ...string) (bool, error) {
	out, err := ctx.Call(op, args...)
	switch op {
	case OpCreateChannel, OpUpdateChannel, OpDeleteChannel, OpDeleteGuildMember,
		OpIsGuildOwner, OpIsGuildAdmin, OpIsChannelAdmin, OpHasGuildRole:
		return out == "1", err
	case OpIsGroupMemberMuted, OpIsGroupMuted, OpIsGroupManagement, OpIsQuotedMessage:
		return beeLogicalReply(out), err
	default:
		return out == "1" || out == "真", err
	}
}

func beeLogicalReply(value string) bool {
	return value == "1" || value == "真" || strings.Contains(strings.ToLower(value), "on")
}

func easyLanguageBoolText(value bool) string {
	if value {
		return "真"
	}
	return "假"
}

func boolText(v bool) string {
	if v {
		return "1"
	}
	return "0"
}
func intText(v int) string { return strconv.Itoa(v) }
func activeIDs(ctx *RobotContext, active bool) (string, string) {
	if active {
		return "", ""
	}
	return ctx.MessageID, ctx.EventID
}

var OpcodeNames = map[int]string{
	1: "输出日志", 2: "发送频道消息", 3: "发送频道私信", 4: "取频道列表",
	5: "取频道详细信息", 6: "取子频道列表", 7: "取子频道详细信息", 8: "创建子频道",
	9: "取子频道在线人数", 10: "取频道成员详细", 11: "修改子频道", 12: "删除子频道",
	13: "删除频道成员", 14: "取频道身份组列表", 15: "创建频道身份组", 16: "修改频道身份组",
	17: "取是否频道主", 18: "取是否频道管理员", 19: "取是否子频道管理员", 20: "取是否指定频道身份组",
	21: "删除频道身份组", 22: "添加频道成员到身份组", 23: "删除频道成员从身份组", 24: "撤回频道消息",
	25: "发送频道引用消息", 26: "发送频道文字卡片消息", 27: "发送频道自定义消息", 28: "发送频道大图卡片消息",
	29: "置频道禁言指定成员", 30: "置频道全员禁言", 31: "取机器人ID", 32: "取机器人信息",
	33: "发送自适应消息", 34: "发送群消息", 35: "发送群视频消息", 36: "发送群语音消息",
	37: "取框架信息", 38: "发送群Markdown消息", 39: "发送群文字卡片消息", 40: "取某人昵称",
	41: "发送群大图卡片消息", 42: "发送自适应大图卡片消息", 43: "发送群缩略图卡片消息", 44: "发送频道缩略图卡片消息",
	45: "上传图片到图床", 46: "响应按钮事件", 47: "发送频道Markdown消息", 48: "取机器人AppID",
	49: "取某人头像", 50: "取某人头像_QQ", 51: "撤回群消息", 52: "发送好友消息",
	53: "发送好友视频消息", 54: "发送好友语音消息", 55: "发送好友Markdown消息", 56: "发送好友文字卡片消息",
	57: "发送好友大图卡片消息", 58: "发送好友缩略图卡片消息", 59: "撤回好友消息", 60: "发送自适应私信消息",
	61: "发表频道表情表态", 62: "删除频道表情表态", 63: "取频道表情表态用户列表", 64: "取机器人统计信息",
	65: "发送群按钮消息", 66: "发送好友按钮消息", 67: "取机器人Token", 68: "取机器人密钥",
	69: "发送群文件", 70: "发送好友文件", 71: "发送群引用消息", 72: "发送好友引用消息",
	73: "取机器人分享链接", 74: "取群基本信息", 75: "取机器人群内状态", 76: "取入群申请列表",
	77: "处理入群请求", 78: "取群内禁言信息", 79: "取群内某人是否被禁言", 80: "取群内是否全员禁言中",
	81: "设置群成员禁言", 82: "取是否为群管理高层",
	83: "查询入群自动审批策略列表", 84: "创建入群自动审批策略", 85: "修改入群自动审批策略",
	86: "删除入群自动审批策略", 87: "执行入群自动审批策略", 88: "编辑入群自动审批策略白名单",
	89: "查询全局自定义菜单", 90: "编辑全局自定义菜单", 91: "查询指令面板列表", 92: "查询指令面板详细",
	93: "创建指令面板", 94: "修改指令面板", 95: "删除指令面板", 96: "编辑指令面板关联对象",
	97: "取群内禁言信息Ex",
	98: "艾特", 99: "艾特全体成员", 100: "嵌入指令_聊天框", 101: "嵌入指令_直接发送",
	102: "取被艾特人ID",
	103: "是否为引用消息回复", 104: "取被引用消息内容",
	105: "文本_图片", 106: "取群消息发送人身份",
	107: "踢出群成员",
	108: "取用户基本信息", 109: "发送好友Markdown消息Ex",
	110: "发送群Markdown消息Ex", 111: "发送频道Markdown消息Ex",
}

// ==================== IPC transport ====================
// IPCMessage 定义 Go 工作进程与 Bee C 壳之间传输的 IPC 消息格式。
type IPCMessage struct {
	Type            string   `json:"type"`
	ID              string   `json:"id,omitempty"`
	Event           string   `json:"event,omitempty"`
	ArgsB64         []string `json:"args_b64,omitempty"`
	InitialRobotB64 string   `json:"initial_robot_b64,omitempty"`
	CommandB64      string   `json:"command_b64,omitempty"`
	ValueB64        string   `json:"value_b64,omitempty"`
	Result          int      `json:"result,omitempty"`
	Error           string   `json:"error,omitempty"`
}

type APITransport interface {
	Call(command []byte) ([]byte, error)
}

type messageWriter func(IPCMessage) error
type messageReader func() (IPCMessage, error)

type IPCClient struct {
	mu     sync.Mutex
	write  messageWriter
	read   messageReader
	nextID uint64
}

var activeTransport APITransport

func setCurrentAPITransport(transport APITransport) { activeTransport = transport }
func currentAPITransport() APITransport             { return activeTransport }

func newIPCClientForTest(write messageWriter, read messageReader) *IPCClient {
	return &IPCClient{write: write, read: read}
}

func (client *IPCClient) Call(command []byte) ([]byte, error) {
	if client == nil || client.write == nil || client.read == nil {
		return nil, errors.New("api_call IPC 未连接")
	}
	client.mu.Lock()
	defer client.mu.Unlock()
	id := fmt.Sprintf("api-%d", atomic.AddUint64(&client.nextID, 1))
	request := IPCMessage{Type: "api_call", ID: id, CommandB64: base64.StdEncoding.EncodeToString(command)}
	if err := client.write(request); err != nil {
		return nil, err
	}
	response, err := client.read()
	if err != nil {
		return nil, err
	}
	if response.Type != "api_result" || response.ID != id {
		return nil, fmt.Errorf("api_result 不匹配: type=%q id=%q, want id=%q", response.Type, response.ID, id)
	}
	if response.Error != "" {
		return nil, errors.New(response.Error)
	}
	value, err := base64.StdEncoding.DecodeString(response.ValueB64)
	if err != nil {
		return nil, fmt.Errorf("解码 api_result: %w", err)
	}
	return value, nil
}
