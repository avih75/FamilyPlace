package main

import (
	_ "embed"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

//go:embed static/admin-users.html
var adminUsersPage []byte

var adminUsersTemplate = parseUITemplate("admin-users", adminUsersPage)

type adminUsersData struct {
	CSRFToken string
	Users     []familyUser
	Error     string
	InviteURL string
	Success   string
	Lang      string
	ReturnURL string
}

func (h *authHandler) adminUsers(w http.ResponseWriter, r *http.Request) {
	admin := h.requireAdmin(w, r)
	if admin == nil {
		return
	}

	users, err := h.store.listUsers(r.Context())
	if err != nil {
		log.Printf("list users: %v", err)
		localizedError(w, r, "Unable to load users", http.StatusInternalServerError)
		return
	}

	csrfToken, err := randomToken()
	if err != nil {
		log.Printf("create admin CSRF token: %v", err)
		localizedError(w, r, "Unable to load user management", http.StatusInternalServerError)
		return
	}
	setAuthCookie(w, csrfCookieName, csrfToken, csrfLifetime, h.secureCookies)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	success := ""
	if r.URL.Query().Get("invited") == "1" {
		success = "invited=1"
	}
	if err := adminUsersTemplate.Execute(w, adminUsersData{
		CSRFToken: csrfToken,
		Users:     users,
		Error:     r.URL.Query().Get("error"),
		InviteURL: r.URL.Query().Get("invitation_url"),
		Success:   success,
		Lang:      languageFromRequest(r),
		ReturnURL: languageReturnURL(r),
	}); err != nil {
		log.Printf("render admin users page: %v", err)
	}
}

func (h *authHandler) inviteLocalUser(w http.ResponseWriter, r *http.Request) {
	admin := h.requireAdmin(w, r)
	if admin == nil {
		return
	}
	if !validCSRF(r) {
		localizedError(w, r, "Invitation request is invalid", http.StatusForbidden)
		return
	}

	email := strings.TrimSpace(r.FormValue("email"))
	role := r.FormValue("role")
	if email == "" || !strings.Contains(email, "@") {
		http.Redirect(w, r, "/admin/users?error=invalid-email", http.StatusSeeOther)
		return
	}
	if role != "admin" && role != "member" {
		http.Redirect(w, r, "/admin/users?error=invalid-role", http.StatusSeeOther)
		return
	}

	token, err := randomToken()
	if err != nil {
		log.Printf("create invitation token: %v", err)
		http.Redirect(w, r, "/admin/users?error=invite-failed", http.StatusSeeOther)
		return
	}
	expiresAt := time.Now().Add(7 * 24 * time.Hour)
	if err := h.store.createInvitation(
		r.Context(),
		email,
		role,
		admin.ID,
		hashInvitationToken(token),
		expiresAt,
	); err != nil {
		log.Printf("create invitation: %v", err)
		http.Redirect(w, r, "/admin/users?error=invite-failed", http.StatusSeeOther)
		return
	}

	link := strings.TrimRight(os.Getenv("FAMILYPLACE_BASE_URL"), "/") + "/signup?token=" + url.QueryEscape(token)
	if err := sendInvitationEmail(email, link); err != nil {
		log.Printf("send invitation email: %v", err)
		http.Redirect(w, r, "/admin/users?invitation_url="+url.QueryEscape(link), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/admin/users?invited=1", http.StatusSeeOther)
}

func (h *authHandler) createLocalUser(w http.ResponseWriter, r *http.Request) {
	if h.requireAdmin(w, r) == nil {
		return
	}
	if !validCSRF(r) {
		localizedError(w, r, "User creation request is invalid", http.StatusForbidden)
		return
	}

	username := strings.TrimSpace(r.FormValue("username"))
	name := strings.TrimSpace(r.FormValue("name"))
	password := r.FormValue("password")
	role := r.FormValue("role")

	if username == "" || name == "" || password == "" {
		http.Redirect(w, r, "/admin/users?error=missing-fields", http.StatusSeeOther)
		return
	}
	if len(username) < 3 {
		http.Redirect(w, r, "/admin/users?error=username-too-short", http.StatusSeeOther)
		return
	}
	if len(password) < 8 {
		http.Redirect(w, r, "/admin/users?error=password-too-short", http.StatusSeeOther)
		return
	}
	if role != "admin" && role != "member" {
		http.Redirect(w, r, "/admin/users?error=invalid-role", http.StatusSeeOther)
		return
	}

	if err := h.store.createLocalUser(r.Context(), username, password, name, role); err != nil {
		log.Printf("create local user: %v", err)
		http.Redirect(w, r, "/admin/users?error=create-failed", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/admin/users", http.StatusSeeOther)
}

func (h *authHandler) setUserActive(w http.ResponseWriter, r *http.Request) {
	admin := h.requireAdmin(w, r)
	if admin == nil {
		return
	}
	if !validCSRF(r) {
		localizedError(w, r, "User update request is invalid", http.StatusForbidden)
		return
	}

	userID := r.PathValue("id")
	active, err := strconv.ParseBool(r.FormValue("active"))
	if userID == "" || err != nil {
		http.Redirect(w, r, "/admin/users?error=invalid-user", http.StatusSeeOther)
		return
	}
	if admin.ID == userID && !active {
		http.Redirect(w, r, "/admin/users?error=cannot-disable-admin", http.StatusSeeOther)
		return
	}

	if err := h.store.setUserActive(r.Context(), userID, active); err != nil {
		log.Printf("set user active state: %v", err)
		http.Redirect(w, r, "/admin/users?error=update-failed", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/admin/users", http.StatusSeeOther)
}

func (h *authHandler) requireAdmin(w http.ResponseWriter, r *http.Request) *familyUser {
	if h.store == nil {
		localizedError(w, r, "User management is unavailable", http.StatusServiceUnavailable)
		return nil
	}

	user := currentUser(r, h.store, h.sessionSecret)
	if user == nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return nil
	}
	if user.Role != "admin" {
		localizedError(w, r, "Admin access required", http.StatusForbidden)
		return nil
	}
	return user
}
