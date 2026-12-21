package extractor

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/MoeForge/moejs"
)

//go:embed ejs/solver.js
var ejsSource string

const solverCallSource = `JSON.stringify(EJSSolver.default(JSON.parse(__requestJSON)))`

// maxDynamicSource bounds the source text the solver may compile at run time. For a
// "player" request it wraps the whole player script into dynamic code, and a current
// player is 2 MB, past the 1 MiB moejs allows by default; httpGetBodyBytes accepts
// players of up to 16 MiB.
const maxDynamicSource = 64 << 20

var (
	compileSolverOnce sync.Once
	solverScript      *moejs.Script
	solverCallScript  *moejs.Script
	errSolverCompile  error
)

// compileSolver compiles the embedded bundle and the expression that calls it once.
// A *moejs.Script is immutable, so every challenge runs the same scripts in a fresh runtime.
func compileSolver() error {
	compileSolverOnce.Do(func() {
		var err error
		if solverScript, err = moejs.CompileScript("ejs/solver.js", ejsSource); err != nil {
			errSolverCompile = fmt.Errorf("compile player solver: %w", err)
			return
		}
		if solverCallScript, err = moejs.CompileScript("ejs/call.js", solverCallSource); err != nil {
			errSolverCompile = fmt.Errorf("compile player solver call: %w", err)
		}
	})

	return errSolverCompile
}

var preparedPlayers = struct {
	sync.Mutex

	code map[[32]byte]string
}{code: map[[32]byte]string{}}

// solvePlayerChallenge runs the pinned EJS solver in an isolated moejs runtime.
// No filesystem, process or network APIs are exposed to the player script.
func solvePlayerChallenge(ctx context.Context, config playerConfig, kind, challenge string) (string, error) {
	key := sha256.Sum256(config)
	preparedPlayers.Lock()
	prepared := preparedPlayers.code[key]
	preparedPlayers.Unlock()
	request := map[string]any{"type": "player", "player": string(config), "output_preprocessed": true, "requests": []any{map[string]any{"type": kind, "challenges": []string{challenge}}}}
	if prepared != "" {
		request["type"] = "preprocessed"
		request["preprocessed_player"] = prepared
		delete(request, "player")
	}

	return runChallengeContext(ctx, request, challenge)
}

func runChallenge(request any, challenge string) (string, error) {
	return runChallengeContext(context.Background(), request, challenge)
}

func runChallengeContext(ctx context.Context, request any, challenge string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := compileSolver(); err != nil {
		return "", err
	}
	data, err := json.Marshal(request)
	if err != nil {
		return "", err
	}
	rt := moejs.NewRuntime(moejs.Options{MaxDynamicSource: maxDynamicSource})
	stop := context.AfterFunc(ctx, func() { rt.Interrupt(ctx.Err()) })
	defer stop()
	timer := time.AfterFunc(20*time.Second, func() { rt.Interrupt("player solver timed out") })
	defer timer.Stop()
	if _, loadErr := rt.RunScript(solverScript); loadErr != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}

		return "", fmt.Errorf("加载播放器求解器失败：%w", loadErr)
	}
	if setErr := rt.SetGlobal("__requestJSON", string(data)); setErr != nil {
		return "", setErr
	}
	value, err := rt.RunScript(solverCallScript)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}

		return "", fmt.Errorf("播放器签名计算失败：%w", err)
	}
	resultJSON, err := rt.ToGo(value)
	if err != nil {
		return "", fmt.Errorf("读取播放器签名结果失败：%w", err)
	}
	text, ok := resultJSON.(string)
	if !ok {
		return "", errors.New("播放器签名结果不是字符串")
	}
	var result struct {
		Type      string `json:"type"`
		Prepared  string `json:"preprocessed_player"`
		Error     string `json:"error"`
		Responses []struct {
			Type  string            `json:"type"`
			Error string            `json:"error"`
			Data  map[string]string `json:"data"`
		} `json:"responses"`
	}
	if err := json.Unmarshal([]byte(text), &result); err != nil {
		return "", err
	}
	if result.Type != "result" || len(result.Responses) != 1 {
		return "", errors.New("播放器求解器未返回结果")
	}
	if result.Prepared != "" {
		if input, ok := request.(map[string]any); ok {
			if player, ok := input["player"].(string); ok {
				key := sha256.Sum256([]byte(player))
				preparedPlayers.Lock()
				if len(preparedPlayers.code) >= 8 {
					for old := range preparedPlayers.code {
						delete(preparedPlayers.code, old)
						break
					}
				}
				preparedPlayers.code[key] = result.Prepared
				preparedPlayers.Unlock()
			}
		}
	}
	response := result.Responses[0]
	if response.Type != "result" {
		return "", fmt.Errorf("播放器挑战求解失败：%s", response.Error)
	}
	decoded := response.Data[challenge]
	if decoded == "" {
		return "", errors.New("播放器签名为空")
	}

	return decoded, nil
}
