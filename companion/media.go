package companion

import "context"

// MediaCommand identifies an explicit media control command, matching pyatv's
// MediaControlCommand enum. Unlike HidPlayPause, which toggles, these commands
// name the state they ask for and can be repeated safely.
type MediaCommand int64

// Media control commands.
const (
	MediaPlay  MediaCommand = 1
	MediaPause MediaCommand = 2
)

// MediaControl sends a media control command to the active media player.
func (c *Client) MediaControl(ctx context.Context, command MediaCommand) error {
	s, err := c.currentSession()
	if err != nil {
		return err
	}
	ctx, cancel := withDefaultTimeout(ctx)
	defer cancel()
	_, err = s.exchangeOpack(ctx, "_mcc", map[string]any{"_mcc": int64(command)})
	return err
}
