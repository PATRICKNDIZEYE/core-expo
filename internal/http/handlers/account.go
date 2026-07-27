package handlers

import (
	"crypto/subtle"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/patrickndizeye/expo-hub/internal/auth"
	"github.com/patrickndizeye/expo-hub/internal/domain"
	"github.com/patrickndizeye/expo-hub/internal/notify"
)

type myAccountData struct {
	U              domain.User
	PasswordAction string
	AllowDelete    bool
}

type myAccountDeleteData struct {
	Masked  string
	Channel string
	Error   string
}

func (d *Deps) currentUser(r *http.Request) (domain.User, error) {
	sess := d.Session(r)
	return d.DB.Users.ByID(r.Context(), sess.UserID)
}

func (d *Deps) MyAccount(w http.ResponseWriter, r *http.Request) {
	u, err := d.currentUser(r)
	if err != nil {
		http.Error(w, "server error", 500)
		return
	}
	d.RenderApp(w, r, "my_account", "Account", myAccountData{
		U: u, PasswordAction: "/my/account/password", AllowDelete: true,
	})
}

func (d *Deps) KTAccount(w http.ResponseWriter, r *http.Request) {
	u, err := d.currentUser(r)
	if err != nil {
		http.Error(w, "server error", 500)
		return
	}
	d.RenderApp(w, r, "my_account", "KT account", myAccountData{
		U: u, PasswordAction: "/kt/account/password",
	})
}

// ---------- Change password ----------

func (d *Deps) MyPasswordChange(w http.ResponseWriter, r *http.Request) {
	accountURL := "/my/account"
	if d.Session(r).Role == domain.RoleKT {
		accountURL = "/kt/account"
	}
	u, err := d.currentUser(r)
	if err != nil {
		http.Error(w, "server error", 500)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", 400)
		return
	}
	cur := r.PostFormValue("current")
	pw := r.PostFormValue("password")
	pw2 := r.PostFormValue("password2")

	if err := auth.VerifyPassword(cur, u.PasswordHash); err != nil {
		d.RedirectFlash(w, r, accountURL, "Current password is incorrect")
		return
	}
	if !validPassword(pw) {
		d.RedirectFlash(w, r, accountURL, "Password must be at least 8 characters with letters and numbers")
		return
	}
	if pw != pw2 {
		d.RedirectFlash(w, r, accountURL, "Passwords do not match")
		return
	}
	hash, err := auth.HashPassword(pw)
	if err != nil {
		http.Error(w, "server error", 500)
		return
	}
	if err := d.DB.Users.UpdatePassword(r.Context(), u.ID, hash); err != nil {
		d.Log.Error("update password", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	d.RedirectFlash(w, r, accountURL, "Password changed")
}

// ---------- Delete account (password re-entry, then OTP confirmation) ----------

func preferredChannel(u domain.User) string {
	if u.Phone != nil && *u.Phone != "" {
		return notify.ChannelWhatsApp
	}
	return notify.ChannelEmail
}

func (d *Deps) MyAccountDeleteStart(w http.ResponseWriter, r *http.Request) {
	u, err := d.currentUser(r)
	if err != nil {
		http.Error(w, "server error", 500)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", 400)
		return
	}
	if err := auth.VerifyPassword(r.PostFormValue("password"), u.PasswordHash); err != nil {
		d.RedirectFlash(w, r, "/my/account", "Incorrect password")
		return
	}
	channel := preferredChannel(u)
	dest, err := d.startVerification(r, u, channel)
	if err != nil {
		d.Log.Error("delete-account otp", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	d.RenderApp(w, r, "my_account_delete", "Delete account", myAccountDeleteData{
		Masked: maskDestination(channel, dest), Channel: channel,
	})
}

func (d *Deps) MyAccountDeleteConfirm(w http.ResponseWriter, r *http.Request) {
	u, err := d.currentUser(r)
	if err != nil {
		http.Error(w, "server error", 500)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", 400)
		return
	}
	c, err := d.DB.OTP.Latest(r.Context(), u.ID)
	if err != nil {
		d.RedirectFlash(w, r, "/my/account", "Code expired — we sent a new one")
		return
	}
	renderErr := func(msg string) {
		d.RenderApp(w, r, "my_account_delete", "Delete account", myAccountDeleteData{
			Masked: maskDestination(c.Channel, c.Destination), Channel: c.Channel, Error: msg,
		})
	}
	if time.Now().After(c.ExpiresAt) {
		if _, err := d.startVerification(r, u, c.Channel); err == nil {
			renderErr("Code expired — we sent a new one")
		} else {
			d.RedirectFlash(w, r, "/my/account", "Code expired — we sent a new one")
		}
		return
	}
	attempts, err := d.DB.OTP.BumpAttempts(r.Context(), c.ID)
	if err != nil || attempts > otpMaxAttempts {
		_ = d.DB.OTP.DeleteForUser(r.Context(), u.ID)
		d.RedirectFlash(w, r, "/my/account", "Wrong code")
		return
	}
	code := strings.TrimSpace(r.PostFormValue("code"))
	if len(code) != 6 || subtle.ConstantTimeCompare(auth.HashToken(code), c.CodeHash) != 1 {
		renderErr("Wrong code")
		return
	}

	// Verified. Remove uploaded files first (the DB row cascade wipes the
	// exhibitor references we need to locate the directories).
	if profiles, err := d.DB.Exhibitors.ListByUser(r.Context(), u.ID); err == nil {
		for _, e := range profiles {
			_ = os.RemoveAll(filepath.Join(d.Cfg.UploadDir, e.ID.String()))
		}
	}
	if err := d.DB.Users.Delete(r.Context(), u.ID); err != nil {
		d.Log.Error("delete account", "err", err)
		http.Error(w, "server error", 500)
		return
	}
	auth.ClearSessionCookie(w, requestSecure(r))
	http.Redirect(w, r, "/?flash=Your+account+has+been+deleted", http.StatusSeeOther)
}
