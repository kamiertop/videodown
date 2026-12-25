// Package websign runs Douyin's original secsdk JavaScript VM inside moejs.
// It is self-contained, performs no network requests and starts no subprocesses.
package websign

import (
	_ "embed"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/MoeForge/moejs"
	"github.com/MoeForge/moejs/engine"
)

//go:embed environment.js
var environmentSource string

//go:embed vendor/runtime_bundler_34.js
var runtimeBundlerSource string

//go:embed vendor/webmssdk.es5.js
var webmssdkSource string

//go:embed vendor/sdk-glue.js
var sdkGlueSource string

const (
	sdkInitSource = `window._SdkGlueInit({self:{aid:6383,pageId:6241},bdms:{aid:6383,pageId:6241,paths:["^/aweme/v1/","^/aweme/v2/"],boe:false,ddrt:8.5,ic:8.5}},{});`
	useSource     = `window.use("webSignUrl")`
	pageURL       = "https://www.douyin.com/user/self"
)

var (
	uifidPattern = regexp.MustCompile(`^[a-fA-F0-9]{64,1000}$`)
	compileOnce  sync.Once
	errCompile   error
	sdkScripts   []*moejs.Script
	sdkInit      *moejs.Script
	useSign      *moejs.Script
)

// compileScripts compiles the embedded sources once. A *moejs.Script is immutable, so every
// signing call runs the same scripts in a fresh runtime.
func compileScripts() error {
	compileOnce.Do(func() {
		for _, source := range []struct {
			name string
			code string
		}{
			{"environment.js", environmentSource},
			{"runtime_bundler_34.js", runtimeBundlerSource},
			{"webmssdk.es5.js", webmssdkSource},
			{"sdk-glue.js", sdkGlueSource},
		} {
			script, err := moejs.CompileScript(source.name, source.code)
			if err != nil {
				errCompile = fmt.Errorf("compile %s: %w", source.name, err)
				return
			}
			sdkScripts = append(sdkScripts, script)
		}
		var err error
		if sdkInit, err = moejs.CompileScript("sdk-init.js", sdkInitSource); err != nil {
			errCompile = fmt.Errorf("compile sdk glue init: %w", err)
			return
		}
		if useSign, err = moejs.CompileScript("use-webSignUrl.js", useSource); err != nil {
			errCompile = fmt.Errorf("compile webSignUrl lookup: %w", err)
		}
	})

	return errCompile
}

// stringNative exposes a Go string function to the scripts. Arguments convert with
// JavaScript's ToString and a call without arguments passes "".
func stringNative(fn func(string) string) moejs.NativeFunc {
	return func(r *engine.Realm, _ engine.Value, args []engine.Value) (engine.Value, error) {
		value := ""
		if len(args) > 0 {
			text, err := r.ToString(args[0])
			if err != nil {
				return engine.Undefined(), err
			}
			value = text.GoString()
		}
		return moejs.String(fn(value)), nil
	}
}

// newRuntime creates the VM of one signing call with the globals the secsdk scripts expect.
func newRuntime(uifid string) (*moejs.Runtime, error) {
	// environment.js assigns window and globalThis, and the SDK patches builtins, so this runtime
	// needs its own mutable intrinsics; moejs otherwise freezes them and shares them between runtimes.
	rt := moejs.NewRuntime(moejs.Options{MutableIntrinsics: true})
	if err := rt.SetGlobal("__uifid", uifid); err != nil {
		return nil, err
	}
	if err := rt.SetGlobal("__pageURL", pageURL); err != nil {
		return nil, err
	}
	// moejs ships atob and btoa of its own; the host versions stay so that the scripts see the same ones as before.
	if err := rt.SetGlobal("atob", stringNative(func(value string) string {
		decoded, _ := base64.StdEncoding.DecodeString(value)
		return string(decoded)
	})); err != nil {
		return nil, err
	}
	if err := rt.SetGlobal("btoa", stringNative(func(value string) string {
		return base64.StdEncoding.EncodeToString([]byte(value))
	})); err != nil {
		return nil, err
	}
	if err := rt.SetGlobal("__unixMillis", moejs.NativeFunc(func(_ *engine.Realm, _ engine.Value, _ []engine.Value) (engine.Value, error) {
		return engine.NumberValue(float64(time.Now().UnixMilli())), nil
	})); err != nil {
		return nil, err
	}

	return rt, nil
}

// signTarget checks the UIFID and that the target is an HTTPS URL under douyin.com.
func signTarget(targetURL, uifid string) (*url.URL, error) {
	if !uifidPattern.MatchString(uifid) {
		return nil, errors.New("uifid must be a 64-1000 character hexadecimal string")
	}
	parsed, err := url.Parse(targetURL)
	if err != nil || parsed.Scheme != "https" || (parsed.Hostname() != "douyin.com" && !strings.HasSuffix(parsed.Hostname(), ".douyin.com")) {
		return nil, errors.New("target URL must be an HTTPS URL under douyin.com")
	}

	return parsed, nil
}

// sign runs the secsdk VM once and returns what its webSignUrl made of targetURL.
func sign(targetURL, uifid string) (Response, error) {
	if err := compileScripts(); err != nil {
		return Response{}, err
	}
	rt, err := newRuntime(uifid)
	if err != nil {
		return Response{}, err
	}
	for _, script := range sdkScripts {
		if _, runErr := rt.RunScript(script); runErr != nil {
			return Response{}, fmt.Errorf("initialize secsdk VM: %w", runErr)
		}
	}
	if _, runErr := rt.RunScript(sdkInit); runErr != nil {
		return Response{}, fmt.Errorf("initialize sdk glue: %w", runErr)
	}
	signURL, err := rt.RunScript(useSign)
	if err != nil {
		return Response{}, fmt.Errorf("resolve webSignUrl: %w", err)
	}
	if !engine.IsCallable(signURL) {
		return Response{}, errors.New("secsdk did not expose webSignUrl")
	}
	signed, err := rt.CallFunction(signURL, engine.Undefined(), moejs.String(targetURL))
	if err != nil {
		return Response{}, fmt.Errorf("execute webSignUrl: %w", err)
	}
	var result Response
	if err := rt.Unmarshal(signed, &result); err != nil {
		return Response{}, fmt.Errorf("decode webSignUrl result: %w", err)
	}
	if result.URL == "" || result.Headers["x-secsdk-web-signature"] == "" {
		return result, errors.New("secsdk policy did not sign this URL")
	}

	return result, nil
}

// Response contains the URL and headers produced by the original webSignUrl VM.
type Response struct {
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
}

// Sign generates x-secsdk-web-signature using Douyin's embedded JavaScript VM.
// UIFID must come from the same account cookies used for the HTTP request.
func Sign(targetURL, uifid string) (Response, error) {
	parsed, err := signTarget(targetURL, uifid)
	if err != nil {
		return Response{}, err
	}

	return sign(parsed.String(), uifid)
}

// XSecSdkWebSignature signs targetURL like Sign and returns the signed URL, which carries
// x-secsdk-web-signature as a query parameter. UIFID must come from the same account cookies
// used for the HTTP request.
func XSecSdkWebSignature(targetURL, uifid string) (string, error) {
	parsed, err := signTarget(targetURL, uifid)
	if err != nil {
		return "", err
	}
	result, err := sign(parsed.String(), uifid)
	if err != nil {
		return "", err
	}

	return result.URL, nil
}
