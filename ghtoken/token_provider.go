package ghtoken

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/bombfork/gh-token-go/internal/providers"
)

type ErrNoCredsProvided struct{}

func (e ErrNoCredsProvided) Error() string {
	return "no credentials provided. check the docs."
}

type GhTokenProvider interface {
	GetToken() (string, error)
}

func NewGhTokenProviderDefault() (GhTokenProvider, error) {
	return NewGhTokenProvider(DefaultGhTokenProviderCfg)
}

func NewGhTokenProvider(cfg GhTokenProviderCfg) (GhTokenProvider, error) {
	appIdStr, isSetAppId := os.LookupEnv(cfg.AppIdVarName)
	appInstIdStr, isSetAppInstId := os.LookupEnv(cfg.AppInstIdVarName)
	appPemKey, isSetAppPrivKey := os.LookupEnv(cfg.AppPemKeyVarName)
	patVal, isSetPatVar := os.LookupEnv(cfg.PatVarName)
	ghApiUrl, isSetGhApiUrl := os.LookupEnv(cfg.GhApiUrlVarName)
	stdPatVal, isSetStdPatVar := os.LookupEnv("GITHUB_TOKEN")
	stdPatAltVal, isSetStdPatAltVar := os.LookupEnv("GH_TOKEN")

	if !isSetGhApiUrl {
		ghApiUrl = "https://api.github.com"
	}

	if isSetAppId && isSetAppInstId && isSetAppPrivKey {
		appId, err := atoiEnv(cfg.AppIdVarName, appIdStr)
		if err != nil {
			return nil, err
		}
		appInstId, err := atoiEnv(cfg.AppInstIdVarName, appInstIdStr)
		if err != nil {
			return nil, err
		}
		// Returning the constructor's results directly would wrap a nil
		// pointer in a non-nil interface on failure.
		p, err := providers.NewGhAppTokenProvider(appPemKey, appId, appInstId, ghApiUrl)
		if err != nil {
			return nil, err
		}
		return p, nil
	} else if isSetPatVar {
		return providers.NewGhPatProvider(patVal)
	} else if isSetStdPatVar {
		return providers.NewGhPatProvider(stdPatVal)
	} else if isSetStdPatAltVar {
		return providers.NewGhPatProvider(stdPatAltVal)
	} else {
		return nil, ErrNoCredsProvided{}
	}
}

// atoiEnv reports a parse failure by variable name only: the value may be a
// secret assigned to the wrong variable.
func atoiEnv(name, value string) (int, error) {
	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("environment variable %s is not a valid integer: %w", name, errors.Unwrap(err))
	}
	return n, nil
}
