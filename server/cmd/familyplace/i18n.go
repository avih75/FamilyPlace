package main

import (
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const languageCookieName = "familyplace_language"

var hebrewTranslations = map[string]string{
	"Language":                          "שפה",
	"FamilyPlace":                       "FamilyPlace",
	"FamilyPlace - Family Hub":          "FamilyPlace - מרכז משפחתי",
	"Application version":               "גרסת היישום",
	"Version":                           "גרסה",
	"Full build commit:":                "מזהה בנייה מלא:",
	"FamilyPlace sign-in":               "כניסה ל-FamilyPlace",
	"Welcome to your family workspace.": "ברוכים הבאים למרחב המשפחתי שלכם.",
	"FamilyPlace brings the everyday details of family life together - from the next shopping trip to the next car reservation.": "FamilyPlace מרכזת את הפרטים היומיומיים של חיי המשפחה - מרשימת הקניות הבאה ועד להזמנת הרכב הבאה.",
	"Sign in to access your family workspace.": "התחברו כדי להיכנס למרחב המשפחתי.",
	"Continue with Google":                     "המשך באמצעות Google",
	"or use a local account":                   "או התחברו עם חשבון מקומי",
	"Username":                                 "שם משתמש",
	"Password":                                 "סיסמה",
	"Sign in":                                  "התחברות",
	"Signed in as":                             "מחובר בתור",
	"Manage users":                             "ניהול משתמשים",
	"Sign out":                                 "התנתקות",
	"Private family workspace":                 "מרחב משפחתי פרטי",
	"Adaptive layout":                          "תצוגה מותאמת",
	"Phone layout":                             "תצוגת טלפון",
	"Desktop layout":                           "תצוגת מחשב",
	"Family menu":                              "תפריט המשפחה",
	"Choose a feature to get started.":         "בחרו אפשרות כדי להתחיל.",
	"Shopping Lists":                           "רשימות קניות",
	"Shared lists, quantities, categories, and completion tracking.": "רשימות משותפות, כמויות, קטגוריות ומעקב אחר השלמת קניות.",
	"Core feature":        "תכונה מרכזית",
	"Open shopping lists": "פתיחת רשימות קניות",
	"Car Reservations":    "הזמנת רכבים",
	"Reserve family cars and prevent overlapping bookings.": "הזמינו רכבים למשפחה ומנעו הזמנות חופפות.",
	"Coming soon":   "בקרוב",
	"Family Events": "אירועים משפחתיים",
	"Plan appointments, celebrations, reminders, and recurring events.": "תכננו פגישות, חגיגות, תזכורות ואירועים חוזרים.",
	"Shared Notes": "פתקים משותפים",
	"Keep household information, lists, and checklists together.": "שמרו במקום אחד מידע לבית, רשימות ורשימות בדיקה.",
	"Notifications": "התראות",
	"Receive timely updates for family activity and reminders.": "קבלו עדכונים ותזכורות על פעילות המשפחה.",
	"Family Members": "בני המשפחה",
	"Invite family members and manage roles and permissions.": "הזמינו בני משפחה ונהלו תפקידים והרשאות.",
	"Store Comparison": "השוואת חנויות",
	"Compare nearby and online stores within a configured radius.": "השוו בין חנויות קרובות ומקוונות באזור שהוגדר.",
	"Future feature": "תכונה עתידית",
	"FamilyPlace - built for the everyday details your family shares.": "FamilyPlace - כל הפרטים היומיומיים שהמשפחה חולקת.",
	"Shopping Lists page title":                                        "רשימות קניות",
	"Create, share, and manage family shopping lists.":                 "צרו, שתפו ונהלו רשימות קניות משפחתיות.",
	"Create a list":            "יצירת רשימה",
	"List name":                "שם הרשימה",
	"List type":                "סוג הרשימה",
	"Mixed":                    "מעורב",
	"Grocery":                  "מכולת",
	"Supermarket":              "סופרמרקט",
	"Household":                "משק בית",
	"Electronics":              "אלקטרוניקה",
	"Beauty":                   "טיפוח ויופי",
	"Other":                    "אחר",
	"Create":                   "יצירה",
	"Your lists":               "הרשימות שלכם",
	"Shopping list created.":   "רשימת הקניות נוצרה.",
	"Shopping List":            "רשימת קניות",
	"list":                     "רשימה",
	"Add product":              "הוספת מוצר",
	"Product name":             "שם המוצר",
	"Quantity":                 "כמות",
	"Description":              "תיאור",
	"Brand":                    "מותג",
	"Store to order":           "חנות להזמנה",
	"Add":                      "הוספה",
	"Products":                 "מוצרים",
	"Copy selected items to":   "העתקת הפריטים שנבחרו אל",
	"Copy selected":            "העתקת הבחירה",
	"Select":                   "בחירה",
	"Store":                    "חנות",
	"Added by":                 "נוסף על ידי",
	"Date":                     "תאריך",
	"Status":                   "מצב",
	"New":                      "חדש",
	"Ordered":                  "הוזמן",
	"Deleted":                  "נמחק",
	"On hold":                  "בהמתנה",
	"Update":                   "עדכון",
	"Duplicate list":           "שכפול רשימה",
	"Share list":               "שיתוף רשימה",
	"User ID":                  "מזהה משתמש",
	"Can add":                  "יכול להוסיף",
	"Can delete":               "יכול למחוק",
	"Can order":                "יכול להזמין",
	"Yes":                      "כן",
	"No":                       "לא",
	"Share":                    "שיתוף",
	"Always-included products": "מוצרים קבועים",
	"Products added here are automatically included in every new list of the selected type.": "מוצרים שיוספו כאן ייכללו אוטומטית בכל רשימה חדשה מהסוג שנבחר.",
	"Add always-included product":     "הוספת מוצר קבוע",
	"templates":                       "תבניות",
	"Create your FamilyPlace account": "יצירת חשבון FamilyPlace",
	"Your invitation is for":          "ההזמנה מיועדת לכתובת",
	"Name":                            "שם",
	"Phone number":                    "מספר טלפון",
	"Create account":                  "יצירת חשבון",
	"User management":                 "ניהול משתמשים",
	"Create local family accounts and enable or disable existing users.": "צרו חשבונות משפחתיים מקומיים והפעילו או השביתו משתמשים קיימים.",
	"Email":                                "דוא״ל",
	"Role":                                 "תפקיד",
	"Member":                               "חבר משפחה",
	"Admin":                                "מנהל",
	"Send invitation":                      "שליחת הזמנה",
	"Family users":                         "משתמשי המשפחה",
	"Action":                               "פעולה",
	"Invite a family user":                 "הזמנת בן משפחה",
	"Active":                               "פעיל",
	"Disabled":                             "מושבת",
	"Disable":                              "השבתה",
	"Enable":                               "הפעלה",
	"invalid-list":                         "פרטי הרשימה אינם תקינים.",
	"create-failed":                        "הפעולה נכשלה.",
	"invalid-type":                         "סוג הרשימה אינו תקין.",
	"duplicate-failed":                     "שכפול הרשימה נכשל.",
	"copy-failed":                          "העתקת הפריטים נכשלה.",
	"share-failed":                         "שיתוף הרשימה נכשל.",
	"add-failed":                           "הוספת המוצר נכשלה.",
	"invalid-status":                       "מצב המוצר אינו תקין.",
	"update-failed":                        "עדכון המשתמש נכשל.",
	"invalid-user":                         "המשתמש אינו תקין.",
	"cannot-disable-admin":                 "אי אפשר להשבית את חשבון המנהל הנוכחי.",
	"invalid-email":                        "כתובת הדוא״ל אינה תקינה.",
	"invalid-role":                         "התפקיד שנבחר אינו תקין.",
	"invite-failed":                        "שליחת ההזמנה נכשלה.",
	"missing-fields":                       "יש למלא את כל השדות.",
	"username-too-short":                   "שם המשתמש חייב להכיל לפחות 3 תווים.",
	"password-too-short":                   "הסיסמה חייבת להכיל לפחות 8 תווים.",
	"invited=1":                            "ההזמנה נשלחה.",
	"Email was not sent. Invitation link:": "הדוא״ל לא נשלח. קישור להזמנה:",
	"Invitation token is missing":          "חסר קוד ההזמנה.",
	"Unable to load invitation":            "לא ניתן לטעון את ההזמנה.",
	"Invitation is invalid or expired":     "ההזמנה אינה תקינה או שפג תוקפה.",
	"All signup fields are required":       "יש למלא את כל שדות ההרשמה.",
	"Google sign-in is not configured":     "התחברות באמצעות Google אינה מוגדרת.",
	"Unable to start sign-in":              "לא ניתן להתחיל את תהליך ההתחברות.",
	"Sign-in state is missing":             "חסר מצב ההתחברות.",
	"Sign-in state is invalid":             "מצב ההתחברות אינו תקין.",
	"Google authorization code is missing": "חסר קוד ההרשאה של Google.",
	"Unable to complete Google sign-in":    "לא ניתן להשלים את ההתחברות באמצעות Google.",
	"Unable to read Google account":        "לא ניתן לקרוא את חשבון Google.",
	"Google account is not verified":       "חשבון Google לא אומת.",
	"Unable to save family account":        "לא ניתן לשמור את חשבון המשפחה.",
	"Unable to create session":             "לא ניתן ליצור הפעלה.",
	"Local sign-in is unavailable":         "התחברות מקומית אינה זמינה.",
	"Sign-in request is invalid":           "בקשת ההתחברות אינה תקינה.",
	"Username and password are required":   "נדרשים שם משתמש וסיסמה.",
	"Unable to sign in":                    "לא ניתן להתחבר.",
	"Invalid username or password":         "שם המשתמש או הסיסמה שגויים.",
	"Password must contain at least 8 characters": "הסיסמה חייבת להכיל לפחות 8 תווים.",
	"Unable to create account":                    "לא ניתן ליצור חשבון.",
	"Sign-out is unavailable":                     "התנתקות אינה זמינה.",
	"Sign-in required":                            "נדרשת התחברות.",
	"Unable to load users":                        "לא ניתן לטעון את המשתמשים.",
	"Unable to load user management":              "לא ניתן לטעון את ניהול המשתמשים.",
	"Invitation request is invalid":               "בקשת ההזמנה אינה תקינה.",
	"User creation request is invalid":            "בקשת יצירת המשתמש אינה תקינה.",
	"User update request is invalid":              "בקשת עדכון המשתמש אינה תקינה.",
	"User management is unavailable":              "ניהול משתמשים אינו זמין.",
	"Admin access required":                       "נדרשת הרשאת מנהל.",
	"Unable to load FamilyPlace":                  "לא ניתן לטעון את FamilyPlace.",
	"Unable to load shopping lists":               "לא ניתן לטעון את רשימות הקניות.",
	"Unable to load shopping list":                "לא ניתן לטעון את רשימת הקניות.",
	"Invalid shopping list request":               "בקשת רשימת הקניות אינה תקינה.",
	"Invalid item request":                        "בקשת המוצר אינה תקינה.",
	"Add permission required":                     "נדרשת הרשאת הוספה.",
	"Invalid status request":                      "בקשת עדכון המצב אינה תקינה.",
	"Order permission required":                   "נדרשת הרשאת הזמנה.",
	"Invalid duplicate request":                   "בקשת שכפול הרשימה אינה תקינה.",
	"List owner access required":                  "נדרשת הרשאת בעלים של הרשימה.",
	"Invalid copy request":                        "בקשת העתקת הפריטים אינה תקינה.",
	"Add permission required for target list":     "נדרשת הרשאת הוספה לרשימת היעד.",
	"Invalid share request":                       "בקשת השיתוף אינה תקינה.",
	"Unable to load shopping templates":           "לא ניתן לטעון את תבניות הקניות.",
	"Admin template request is invalid":           "בקשת תבנית המנהל אינה תקינה.",
	"Invalid language":                            "השפה שנבחרה אינה תקינה.",
	"Signup request is invalid":                   "בקשת ההרשמה אינה תקינה.",
	"Unable to load signup":                       "לא ניתן לטעון את טופס ההרשמה.",
	"type.grocery":                                "מכולת",
	"type.supermarket":                            "סופרמרקט",
	"type.household":                              "משק בית",
	"type.electric":                               "אלקטרוניקה",
	"type.beauty":                                 "טיפוח ויופי",
	"type.mixed":                                  "מעורב",
	"type.other":                                  "אחר",
	"status.new":                                  "חדש",
	"status.ordered":                              "הוזמן",
	"status.deleted":                              "נמחק",
	"status.on_hold":                              "בהמתנה",
	"role.member":                                 "חבר משפחה",
	"role.admin":                                  "מנהל",
}

var englishErrorTranslations = map[string]string{
	"invalid-list":         "Please enter a list name and choose a valid type.",
	"create-failed":        "The operation could not be completed.",
	"invalid-type":         "The selected list type is invalid.",
	"duplicate-failed":     "The list could not be duplicated.",
	"copy-failed":          "The items could not be copied.",
	"share-failed":         "The list could not be shared.",
	"add-failed":           "The product could not be added.",
	"invalid-status":       "The selected status is invalid.",
	"update-failed":        "The user could not be updated.",
	"invalid-user":         "The selected user is invalid.",
	"cannot-disable-admin": "You cannot disable the current administrator account.",
	"invalid-email":        "Enter a valid email address.",
	"invalid-role":         "The selected role is invalid.",
	"invite-failed":        "The invitation could not be sent.",
	"missing-fields":       "Complete all required fields.",
	"username-too-short":   "Usernames must contain at least 3 characters.",
	"password-too-short":   "Passwords must contain at least 8 characters.",
	"invited=1":            "The invitation was sent.",
	"type.grocery":         "Grocery",
	"type.supermarket":     "Supermarket",
	"type.household":       "Household",
	"type.electric":        "Electronics",
	"type.beauty":          "Beauty",
	"type.mixed":           "Mixed",
	"type.other":           "Other",
	"status.new":           "New",
	"status.ordered":       "Ordered",
	"status.deleted":       "Deleted",
	"status.on_hold":       "On hold",
	"role.member":          "Member",
	"role.admin":           "Admin",
}

var uiTemplateFuncs = template.FuncMap{
	"t": translate,
}

const languageSwitchTemplate = `{{define "language-switch"}}
<nav class="language-switch" aria-label="{{t .Lang "Language"}}">
  <a href="/language?lang=he&amp;return={{.ReturnURL}}" lang="he">עברית</a>
  <a href="/language?lang=en&amp;return={{.ReturnURL}}" lang="en">English</a>
</nav>
{{end}}`

func translate(language string, text string) string {
	if language == "he" {
		if translated, ok := hebrewTranslations[text]; ok {
			return translated
		}
		return text
	}
	if translated, ok := englishErrorTranslations[text]; ok {
		return translated
	}
	return text
}

func localizedError(w http.ResponseWriter, r *http.Request, message string, status int) {
	http.Error(w, translate(languageFromRequest(r), message), status)
}

func parseUITemplate(name string, source []byte) *template.Template {
	return template.Must(
		template.New(name).Funcs(uiTemplateFuncs).Parse(languageSwitchTemplate + string(source)),
	)
}

func languageFromRequest(r *http.Request) string {
	cookie, err := r.Cookie(languageCookieName)
	if err == nil && (cookie.Value == "en" || cookie.Value == "he") {
		return cookie.Value
	}
	return "he"
}

func languageReturnURL(r *http.Request) string {
	if r.URL == nil || r.URL.RequestURI() == "" {
		return "/"
	}
	return r.URL.RequestURI()
}

func setLanguage(w http.ResponseWriter, r *http.Request, secure bool) {
	language := r.URL.Query().Get("lang")
	if language != "en" && language != "he" {
		localizedError(w, r, "Invalid language", http.StatusBadRequest)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     languageCookieName,
		Value:    language,
		Path:     "/",
		MaxAge:   int((365 * 24 * time.Hour).Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})

	returnTo := r.URL.Query().Get("return")
	parsed, err := url.Parse(returnTo)
	if err != nil || parsed.IsAbs() || parsed.Host != "" || !strings.HasPrefix(parsed.Path, "/") || strings.HasPrefix(parsed.Path, "//") || strings.Contains(returnTo, "\\") {
		returnTo = "/"
	}
	http.Redirect(w, r, returnTo, http.StatusSeeOther)
}
