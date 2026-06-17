package notify

import (
	"github.com/cloudfoundry-community/doomsday/server/notify/backend"
	"github.com/cloudfoundry-community/doomsday/server/notify/schedule"
)

type Config struct {
	Backend     backend.Config  `yaml:"backend"`
	Schedule    schedule.Config `yaml:"schedule"`
	DoomsdayURL string          `yaml:"doomsday_url"`
}
