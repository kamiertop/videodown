package storage

import "errors"

// CloseAction records the user's choice for closing the main window.
type CloseAction int

const (
	CloseActionUnset CloseAction = iota
	CloseActionExit
	CloseActionTray
)

// UnmarshalText reads legacy booleans. TOML integers decode directly into CloseAction.
func (a *CloseAction) UnmarshalText(text []byte) error {
	switch string(text) {
	case "false":
		*a = CloseActionExit
	case "true":
		*a = CloseActionTray
	default:
		return errors.New("无效的关闭窗口行为")
	}

	return nil
}

func closeAction(toTray bool) CloseAction {
	if toTray {
		return CloseActionTray
	}

	return CloseActionExit
}

func (s *Store) CloseToTray() (enabled, configured bool, err error) {
	action := s.Config().App.CloseAction
	return action != CloseActionExit, action != CloseActionUnset, nil
}

func (s *Store) SetCloseToTray(enabled bool) error {
	return s.UpdateConfig(func(c *Config) error {
		c.App.CloseAction = closeAction(enabled)
		return nil
	})
}
