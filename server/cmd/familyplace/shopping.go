package main

import (
	"context"
	_ "embed"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type shoppingList struct {
	ID        string
	Name      string
	ListType  string
	OwnerID   string
	CreatedAt time.Time
}

type shoppingItem struct {
	ID          string
	ProductName string
	Quantity    string
	Description string
	Brand       string
	Store       string
	AddedBy     string
	AddedAt     time.Time
	Status      string
}

type shoppingPermissions struct {
	CanAdd    bool
	CanDelete bool
	CanOrder  bool
	CanShare  bool
}

type shoppingTemplate struct {
	ID          string
	ListType    string
	ProductName string
	Quantity    string
	Description string
	Brand       string
	Store       string
}

type shoppingStore interface {
	listShoppingLists(context.Context, string) ([]shoppingList, error)
	createShoppingList(context.Context, string, string, string) (*shoppingList, error)
	getShoppingList(context.Context, string, string) (*shoppingList, []shoppingItem, shoppingPermissions, error)
	addShoppingItem(context.Context, string, string, string, string, string, string, string) error
	updateShoppingItemStatus(context.Context, string, string) error
	deleteShoppingItem(context.Context, string) error
	duplicateShoppingList(context.Context, string, string) (*shoppingList, error)
	copyShoppingItems(context.Context, string, string, string, []string) error
	shareShoppingList(context.Context, string, string, bool, bool, bool) error
	listShoppingTemplates(context.Context, string) ([]shoppingTemplate, error)
	createShoppingTemplate(context.Context, string, string, string, string, string, string) error
}

type shoppingHandler struct {
	store         shoppingStore
	auth          authStore
	sessionSecret string
	secureCookies bool
}

//go:embed static/shopping.html
var shoppingPage []byte

//go:embed static/shopping-list.html
var shoppingListPage []byte

//go:embed static/shopping-templates.html
var shoppingTemplatesPage []byte

var shoppingTemplatePage = parseUITemplate("shopping", shoppingPage)

var shoppingListTemplate = parseUITemplate("shopping-list", shoppingListPage)

var shoppingTemplatesTemplate = parseUITemplate("shopping-templates", shoppingTemplatesPage)

type shoppingIndexData struct {
	CSRFToken string
	Lists     []shoppingList
	Error     string
	Success   string
	Lang      string
	ReturnURL string
}

type shoppingListData struct {
	CSRFToken   string
	List        shoppingList
	Items       []shoppingItem
	Permissions shoppingPermissions
	Lists       []shoppingList
	Error       string
	Lang        string
	ReturnURL   string
}

type shoppingTemplatesData struct {
	CSRFToken string
	ListType  string
	Templates []shoppingTemplate
	Error     string
	Lang      string
	ReturnURL string
}

func (h *shoppingHandler) index(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil {
		return
	}
	lists, err := h.store.listShoppingLists(r.Context(), user.ID)
	if err != nil {
		log.Printf("list shopping lists: %v", err)
		localizedError(w, r, "Unable to load shopping lists", http.StatusInternalServerError)
		return
	}
	csrfToken, err := randomToken()
	if err != nil {
		localizedError(w, r, "Unable to load shopping lists", http.StatusInternalServerError)
		return
	}
	setAuthCookie(w, csrfCookieName, csrfToken, csrfLifetime, h.secureCookies)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	success := ""
	if r.URL.Query().Get("created") == "1" {
		success = "Shopping list created."
	}
	if err := shoppingTemplatePage.Execute(w, shoppingIndexData{
		CSRFToken: csrfToken,
		Lists:     lists,
		Error:     r.URL.Query().Get("error"),
		Success:   success,
		Lang:      languageFromRequest(r),
		ReturnURL: languageReturnURL(r),
	}); err != nil {
		log.Printf("render shopping lists: %v", err)
	}
}

func (h *shoppingHandler) createList(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil || !validCSRF(r) {
		localizedError(w, r, "Invalid shopping list request", http.StatusForbidden)
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	listType := r.FormValue("list_type")
	if name == "" || !validListType(listType) {
		http.Redirect(w, r, "/shopping?error=invalid-list", http.StatusSeeOther)
		return
	}
	if _, err := h.store.createShoppingList(r.Context(), user.ID, name, listType); err != nil {
		log.Printf("create shopping list: %v", err)
		http.Redirect(w, r, "/shopping?error=create-failed", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/shopping?created=1", http.StatusSeeOther)
}

func (h *shoppingHandler) viewList(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil {
		return
	}
	listID := r.PathValue("id")
	list, items, permissions, err := h.store.getShoppingList(r.Context(), user.ID, listID)
	if err != nil {
		log.Printf("get shopping list: %v", err)
		localizedError(w, r, "Unable to load shopping list", http.StatusForbidden)
		return
	}
	lists, err := h.store.listShoppingLists(r.Context(), user.ID)
	if err != nil {
		localizedError(w, r, "Unable to load shopping lists", http.StatusInternalServerError)
		return
	}
	csrfToken, err := randomToken()
	if err != nil {
		localizedError(w, r, "Unable to load shopping list", http.StatusInternalServerError)
		return
	}
	setAuthCookie(w, csrfCookieName, csrfToken, csrfLifetime, h.secureCookies)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := shoppingListTemplate.Execute(w, shoppingListData{
		CSRFToken:   csrfToken,
		List:        *list,
		Items:       items,
		Permissions: permissions,
		Lists:       lists,
		Error:       r.URL.Query().Get("error"),
		Lang:        languageFromRequest(r),
		ReturnURL:   languageReturnURL(r),
	}); err != nil {
		log.Printf("render shopping list: %v", err)
	}
}

func (h *shoppingHandler) addItem(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil || !validCSRF(r) {
		localizedError(w, r, "Invalid item request", http.StatusForbidden)
		return
	}
	listID := r.PathValue("id")
	_, _, permissions, err := h.store.getShoppingList(r.Context(), user.ID, listID)
	if err != nil || !permissions.CanAdd {
		localizedError(w, r, "Add permission required", http.StatusForbidden)
		return
	}
	if err := h.store.addShoppingItem(
		r.Context(),
		listID,
		user.ID,
		r.FormValue("product_name"),
		r.FormValue("quantity"),
		r.FormValue("description"),
		r.FormValue("brand"),
		r.FormValue("store"),
	); err != nil {
		log.Printf("add shopping item: %v", err)
		http.Redirect(w, r, "/shopping/lists/"+listID+"?error=add-failed", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/shopping/lists/"+listID, http.StatusSeeOther)
}

func (h *shoppingHandler) updateStatus(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil || !validCSRF(r) {
		localizedError(w, r, "Invalid status request", http.StatusForbidden)
		return
	}
	listID := r.PathValue("id")
	_, _, permissions, err := h.store.getShoppingList(r.Context(), user.ID, listID)
	if err != nil || !permissions.CanOrder {
		localizedError(w, r, "Order permission required", http.StatusForbidden)
		return
	}
	status := r.FormValue("status")
	if !validStatus(status) {
		http.Redirect(w, r, "/shopping/lists/"+listID+"?error=invalid-status", http.StatusSeeOther)
		return
	}
	if err := h.store.updateShoppingItemStatus(r.Context(), r.PathValue("itemId"), status); err != nil {
		http.Redirect(w, r, "/shopping/lists/"+listID+"?error=update-failed", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/shopping/lists/"+listID, http.StatusSeeOther)
}

func (h *shoppingHandler) duplicateList(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil || !validCSRF(r) {
		localizedError(w, r, "Invalid duplicate request", http.StatusForbidden)
		return
	}
	_, _, permissions, err := h.store.getShoppingList(r.Context(), user.ID, r.PathValue("id"))
	if err != nil || !permissions.CanShare {
		localizedError(w, r, "List owner access required", http.StatusForbidden)
		return
	}
	list, err := h.store.duplicateShoppingList(r.Context(), r.PathValue("id"), user.ID)
	if err != nil {
		http.Redirect(w, r, "/shopping?error=duplicate-failed", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/shopping/lists/"+list.ID, http.StatusSeeOther)
}

func (h *shoppingHandler) copyItems(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil || !validCSRF(r) {
		localizedError(w, r, "Invalid copy request", http.StatusForbidden)
		return
	}
	targetID := r.FormValue("target_list")
	itemIDs := r.Form["item_id"]
	if targetID == "" || len(itemIDs) == 0 {
		http.Redirect(w, r, "/shopping/lists/"+r.PathValue("id")+"?error=copy-failed", http.StatusSeeOther)
		return
	}
	_, _, targetPermissions, err := h.store.getShoppingList(r.Context(), user.ID, targetID)
	if err != nil || !targetPermissions.CanAdd {
		localizedError(w, r, "Add permission required for target list", http.StatusForbidden)
		return
	}
	if err := h.store.copyShoppingItems(r.Context(), r.PathValue("id"), targetID, user.ID, itemIDs); err != nil {
		http.Redirect(w, r, "/shopping/lists/"+r.PathValue("id")+"?error=copy-failed", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/shopping/lists/"+targetID, http.StatusSeeOther)
}

func (h *shoppingHandler) shareList(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil || !validCSRF(r) {
		localizedError(w, r, "Invalid share request", http.StatusForbidden)
		return
	}
	_, _, permissions, err := h.store.getShoppingList(r.Context(), user.ID, r.PathValue("id"))
	if err != nil || !permissions.CanShare {
		localizedError(w, r, "List owner access required", http.StatusForbidden)
		return
	}
	canAdd, _ := strconv.ParseBool(r.FormValue("can_add"))
	canDelete, _ := strconv.ParseBool(r.FormValue("can_delete"))
	canOrder, _ := strconv.ParseBool(r.FormValue("can_order"))
	if err := h.store.shareShoppingList(
		r.Context(),
		r.PathValue("id"),
		r.FormValue("user_id"),
		canAdd,
		canDelete,
		canOrder,
	); err != nil {
		http.Redirect(w, r, "/shopping/lists/"+r.PathValue("id")+"?error=share-failed", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/shopping/lists/"+r.PathValue("id"), http.StatusSeeOther)
}

func (h *shoppingHandler) templates(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil || user.Role != "admin" {
		localizedError(w, r, "Admin access required", http.StatusForbidden)
		return
	}
	listType := r.URL.Query().Get("list_type")
	if !validListType(listType) {
		listType = "mixed"
	}
	templates, err := h.store.listShoppingTemplates(r.Context(), listType)
	if err != nil {
		localizedError(w, r, "Unable to load shopping templates", http.StatusInternalServerError)
		return
	}
	csrfToken, err := randomToken()
	if err != nil {
		localizedError(w, r, "Unable to load shopping templates", http.StatusInternalServerError)
		return
	}
	setAuthCookie(w, csrfCookieName, csrfToken, csrfLifetime, h.secureCookies)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := shoppingTemplatesTemplate.Execute(w, shoppingTemplatesData{
		CSRFToken: csrfToken,
		ListType:  listType,
		Templates: templates,
		Error:     r.URL.Query().Get("error"),
		Lang:      languageFromRequest(r),
		ReturnURL: languageReturnURL(r),
	}); err != nil {
		log.Printf("render shopping templates: %v", err)
	}
}

func (h *shoppingHandler) createTemplate(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil || user.Role != "admin" || !validCSRF(r) {
		localizedError(w, r, "Admin template request is invalid", http.StatusForbidden)
		return
	}
	listType := r.FormValue("list_type")
	if !validListType(listType) {
		http.Redirect(w, r, "/shopping/templates?error=invalid-type", http.StatusSeeOther)
		return
	}
	if err := h.store.createShoppingTemplate(
		r.Context(),
		listType,
		r.FormValue("product_name"),
		r.FormValue("quantity"),
		r.FormValue("description"),
		r.FormValue("brand"),
		r.FormValue("store"),
	); err != nil {
		log.Printf("create shopping template: %v", err)
		http.Redirect(w, r, "/shopping/templates?error=create-failed", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/shopping/templates?list_type="+listType, http.StatusSeeOther)
}

func (h *shoppingHandler) requireUser(w http.ResponseWriter, r *http.Request) *familyUser {
	user := currentUser(r, h.auth, h.sessionSecret)
	if user == nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return nil
	}
	return user
}

func validListType(value string) bool {
	switch value {
	case "grocery", "supermarket", "household", "electric", "beauty", "mixed", "other":
		return true
	default:
		return false
	}
}

func validStatus(value string) bool {
	return value == "new" || value == "ordered" || value == "deleted" || value == "on_hold"
}
