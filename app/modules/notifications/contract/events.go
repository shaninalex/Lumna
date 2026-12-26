package contract

// NotificationCreated is published after a notification and its recipients
// are stored.
type NotificationCreated struct {
	NotificationId int    `json:"notification_id"`
	Type           string `json:"type"`
	RecipientIds   []int  `json:"recipient_ids"`
}

func (n NotificationCreated) EventName() string {
	return "notification/created"
}
