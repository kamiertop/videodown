package bilibili

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	biliapi "github.com/kamiertop/videodown/bilibili/api"
	"github.com/kamiertop/videodown/bilibili/model"
	"github.com/kamiertop/videodown/internal/gui/guiruntime"
)

// TestRailAvatarLoadsOnFollowsPage covers the account avatar at the foot of
// the rail: a placeholder until its picture lands, then the picture.
func TestRailAvatarLoadsOnFollowsPage(t *testing.T) {
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := range 32 {
		for x := range 32 {
			img.Set(x, y, color.RGBA{R: 220, G: 30, B: 30, A: 255})
		}
	}
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(buf.Bytes()) }))
	defer srv.Close()

	s := NewState()
	s.auth.loggedIn = true
	s.follows.list.Loaded = true
	s.follows.list.Data = model.FollowData{Total: 1, List: []model.FollowDataList{{Mid: 42, Uname: "测试UP主", Sign: "签名"}}}
	// Image answers land on the window's thread, as Window.Update posts them.
	pending := make(chan func(), 1)
	runtime := guiruntime.Runtime{
		Run: func(func() error, func(error)) {},
		Image: func(work func() error, done func(error)) {
			go func() {
				err := work()
				pending <- func() { done(err) }
			}()
		},
	}
	s.Configure(&biliapi.BiliBili{}, runtime)
	test := routeTester(s, "/bilibili/up")
	t.Cleanup(test.Close)
	s.auth.account.Face = srv.URL + "/avatar.png"
	s.refreshResources()
	requireTexts(t, test, "测试UP主")
	account, ok := test.Find("账号")
	if !ok {
		t.Fatal("the rail's account button is missing")
	}
	// The avatar sits centered above the account button, 32 DIPs wide.
	avatar := func() (int, int) { return int(account.X + account.W/2), int(account.Y - 18) }
	x, y := avatar()
	if before := test.Image().RGBAAt(x, y); before.R < 200 {
		t.Fatalf("placeholder not drawn before the picture lands: %v", before)
	}
	select {
	case finish := <-pending:
		finish()
		test.Frame()
	case <-time.After(3 * time.Second):
		t.Fatal("rail did not request the avatar after account info arrived")
	}
	if after := test.Image().RGBAAt(x, y); after.R != 220 || after.G != 30 {
		t.Fatalf("avatar not drawn once loaded: %v", after)
	}
	s.auth.loggedIn = false
	s.refreshResources()
	test.Frame()
	if after := test.Image().RGBAAt(x, y); after.R == 220 && after.G == 30 {
		t.Fatal("avatar is still drawn after logout")
	}
	checkClean(t, test)
}
