package ledger

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config là phần `ledger:` của ledger/config.yaml.
type Config struct {
	IdempotencyWindowSeconds int `yaml:"idempotency_window_seconds"`
	SettleAfterMinutes       int `yaml:"settle_after_minutes"`
	PostingBatchSize         int `yaml:"posting_batch_size"`
}

func LoadConfig(path string) (Config, error) {
	var file struct {
		Ledger Config `yaml:"ledger"`
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	err = yaml.Unmarshal(raw, &file)
	return file.Ledger, err
}

func (c Config) IdempotencyWindow() time.Duration {
	return time.Duration(c.IdempotencyWindowSeconds) * time.Second
}

func (c Config) SettleAfter() time.Duration {
	return time.Duration(c.SettleAfterMinutes) * time.Minute
}


// == ghi chú thay đổi ==
// - Sweep cửa sổ idempotency mỗi phút
