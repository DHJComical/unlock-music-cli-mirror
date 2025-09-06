//go:build !darwin

package qmc

import (
	"go.uber.org/zap"
	"unlock-music.dev/cli/algo/common"
)

func LoadMMKVOrDefault(path string, key string, logger *zap.Logger) (result common.QMCKeys, err error) {
	// Stub: do nothing
	return nil, nil
}
