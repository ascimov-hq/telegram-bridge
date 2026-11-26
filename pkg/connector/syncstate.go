package connector

import (
	"maunium.net/go/mautrix/bridgev2/status"
)

const takeoutPendingError status.BridgeStateErrorCode = "tg-takeout-pending"

func (tc *TelegramClient) firstSyncPending() bool {
	return !tc.metadata.IsBot && !tc.metadata.DialogSyncComplete
}

func (tc *TelegramClient) sendReadyState(info map[string]any) {
	state := status.BridgeState{StateEvent: status.StateConnected, Info: info}
	if tc.firstSyncPending() {
		state.StateEvent = status.StateBackfilling
	}
	tc.userLogin.BridgeState.Send(state)
}

func (tc *TelegramClient) sendTakeoutPending() {
	tc.userLogin.BridgeState.Send(status.BridgeState{
		StateEvent: status.StateBackfilling,
		Error:      takeoutPendingError,
		Message:    "Approve the data export request in the Telegram app to import your full chat history",
		UserAction: status.UserActionOpenNative,
	})
}
