package bootstrap

import (
	"context"

	authc "gitlab.com/shaninalex/lumna/app/modules/auth/contract"
	"gitlab.com/shaninalex/lumna/app/modules/notifications/contract"
	"gitlab.com/shaninalex/lumna/app/platform/database"
	"gitlab.com/shaninalex/lumna/app/platform/realtime"
)

type notificationPusher struct{ hub *realtime.Hub }

func (p notificationPusher) Push(ctx context.Context, ids []int, v contract.NotificationView) {
	database.AfterCommit(ctx, func() {
		p.hub.Send(ids, realtime.Envelope{Name: "notification.created", Payload: v})
	})
}

type sessionDisconnector struct{ hub *realtime.Hub }

var _ authc.SessionDisconnector = sessionDisconnector{}

func (d sessionDisconnector) DisconnectSession(ctx context.Context, sessionID int) {
	database.AfterCommit(ctx, func() {
		d.hub.DisconnectSession(sessionID)
	})
}

func (d sessionDisconnector) DisconnectIdentity(ctx context.Context, identityID int, exceptSessionID int) {
	database.AfterCommit(ctx, func() {
		d.hub.DisconnectIdentity(identityID, exceptSessionID)
	})
}
