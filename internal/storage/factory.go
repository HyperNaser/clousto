package storage

import (
	"fmt"

	"github.com/spf13/viper"
)

func GetProvider(alias string) (Provider, error) {
	account := viper.GetStringMapString("accounts." + alias)
	if len(account) == 0 {
		return nil, fmt.Errorf("account %s not found", alias)
	}

	switch account["provider"] {
	case "Backblaze B2":
		return NewB2Provider(account["key_id"], account["app_key"], account["endpoint"]), nil
	case "AWS S3":
		// return NewS3Provider(...)
	}

	return nil, fmt.Errorf("unsupported provider")
}
