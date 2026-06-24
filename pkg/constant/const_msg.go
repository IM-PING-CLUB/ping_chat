package constant

// session_type 会话类型
const (
	SessionTypeDirect  = "direct"
	SessionTypeGroup   = "group"
	SessionTypeChannel = "channel"
)

// MessageType 消息类型枚举
type MessageType int

const (
	MessageTypeText                        MessageType = 1
	MessageTypeImage                       MessageType = 2
	MessageTypeVoice                       MessageType = 3
	MessageTypeVideo                       MessageType = 4
	MessageTypeFile                        MessageType = 5
	MessageTypeContact                     MessageType = 6
	MessageTypeNotification                MessageType = 7
	MessageTypeMeeting                     MessageType = 8
	MessageTypeAT                          MessageType = 9
	MessageTypeLinks                       MessageType = 20
	MessageTypeGroupHideableSys            MessageType = 999
	MessageTypeSys                         MessageType = 1000
	MessageTypeDeleted                     MessageType = 1001
	MessageTypeBlock                       MessageType = 1002
	MessageTypeClearMessages               MessageType = 1003
	MessageTypeRestrict                    MessageType = 1004
	MessageTypeUnrestrict                  MessageType = 1005
	MessageTypeMsgEdited                   MessageType = 1006
	MessageTypeGroupHideSystemNotification MessageType = 1007
	MessageTypeMessageReaded               MessageType = 2000
)

const (
	MessageTypeStringText                        = "TEXT"
	MessageTypeStringImage                       = "IMAGE"
	MessageTypeStringVoice                       = "VOICE"
	MessageTypeStringVideo                       = "VIDEO"
	MessageTypeStringFile                        = "FILE"
	MessageTypeStringContact                     = "CONTACT"
	MessageTypeStringAT                          = "AT"
	MessageTypeStringMeeting                     = "MEETING"
	MessageTypeStringDeleted                     = "DELETED"
	MessageTypeStringLinks                       = "LINKS"
	MessageTypeStringBlock                       = "BLOCK"
	MessageTypeStringUnrestrict                  = "UNRESTRICT"
	MessageTypeStringRestrict                    = "RESTRICT"
	MessageTypeStringMsgEdited                   = "MESSAGE_EDITED"
	MessageTypeStringClearMessages               = "CLEAR_MESSAGES"
	MessageTypeStringGroupHideableSys            = "GROUP_HIDEABLE_SYS"
	MessageTypeStringSys                         = "SYS"
	MessageTypeStringGroupHideSystemNotification = "GROUP_HIDE_SYSTEM_NOTIFICATION"
	MessageTypeStringMessageReaded               = "MESSAGE_READED"
)

// String 实现 fmt.Stringer 接口
func (m MessageType) String() string {
	switch m {
	case MessageTypeText:
		return MessageTypeStringText
	case MessageTypeImage:
		return MessageTypeStringImage
	case MessageTypeVoice:
		return MessageTypeStringVoice
	case MessageTypeVideo:
		return MessageTypeStringVideo
	case MessageTypeFile:
		return MessageTypeStringFile
	case MessageTypeContact:
		return MessageTypeStringContact
	case MessageTypeNotification:
		return MessageTypeStringText
	case MessageTypeMeeting:
		return MessageTypeStringMeeting
	case MessageTypeAT:
		return MessageTypeStringAT
	case MessageTypeLinks:
		return MessageTypeStringLinks
	case MessageTypeGroupHideableSys:
		return MessageTypeStringGroupHideableSys
	case MessageTypeSys:
		return MessageTypeStringSys
	case MessageTypeDeleted:
		return MessageTypeStringDeleted
	case MessageTypeBlock:
		return MessageTypeStringBlock
	case MessageTypeClearMessages:
		return MessageTypeStringClearMessages
	case MessageTypeRestrict:
		return MessageTypeStringRestrict
	case MessageTypeUnrestrict:
		return MessageTypeStringUnrestrict
	case MessageTypeMsgEdited:
		return MessageTypeStringMsgEdited
	case MessageTypeGroupHideSystemNotification:
		return MessageTypeStringGroupHideSystemNotification
	case MessageTypeMessageReaded:
		return MessageTypeStringMessageReaded
	default:
		return "UNKNOWN"
	}
}

// ParseMessageType 从字符串解析为枚举
func ParseMessageType(s string) (MessageType, bool) {
	switch s {
	case MessageTypeStringText:
		return MessageTypeText, true
	case MessageTypeStringImage:
		return MessageTypeImage, true
	case MessageTypeStringVoice:
		return MessageTypeVoice, true
	case MessageTypeStringVideo:
		return MessageTypeVideo, true
	case MessageTypeStringFile:
		return MessageTypeFile, true
	case MessageTypeStringContact:
		return MessageTypeContact, true
	case MessageTypeStringAT:
		return MessageTypeAT, true
	case MessageTypeStringMeeting:
		return MessageTypeMeeting, true
	case MessageTypeStringDeleted:
		return MessageTypeDeleted, true
	case MessageTypeStringLinks:
		return MessageTypeLinks, true
	case MessageTypeStringBlock:
		return MessageTypeBlock, true
	case MessageTypeStringUnrestrict:
		return MessageTypeUnrestrict, true
	case MessageTypeStringRestrict:
		return MessageTypeRestrict, true
	case MessageTypeStringMsgEdited:
		return MessageTypeMsgEdited, true
	case MessageTypeStringClearMessages:
		return MessageTypeClearMessages, true
	case MessageTypeStringGroupHideableSys:
		return MessageTypeGroupHideableSys, true
	case MessageTypeStringGroupHideSystemNotification:
		return MessageTypeGroupHideSystemNotification, true
	case MessageTypeStringSys:
		return MessageTypeSys, true
	case MessageTypeStringMessageReaded:
		return MessageTypeMessageReaded, true
	default:
		return 0, false
	}
}
