package authcontroller

import (
	"errors"
	"html/template"
	"net/http"
	"time"

	"github.com/brogoeh/go_auth/config"
	"github.com/brogoeh/go_auth/entities"
	"github.com/brogoeh/go_auth/models/usermodel"
	"golang.org/x/crypto/bcrypt"
)

func Index(w http.ResponseWriter, r *http.Request) {
	// check session true or false ===============
	session, _ := config.Store.Get(r, config.SESSION_ID)

	if len(session.Values) == 0 {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	} else {
		if session.Values["loggedIn"] != true {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
		} else {
			data := map[string]any{
				"username": session.Values["username"],
				"fullname": session.Values["fullname"],
			}
			temp, err := template.ParseFiles("views/index.html")

			if err != nil {
				panic(err)
			}

			temp.Execute(w, data)
		}
	}
}

func Login(w http.ResponseWriter, r *http.Request) {
	session, _ := config.Store.Get(r, config.SESSION_ID)
	if session.Values["loggedIn"] != true {

		if r.Method == "GET" {
			temp, err := template.ParseFiles("views/auth/login.html")
			if err != nil {
				panic(err)
			}
			temp.Execute(w, nil)
		}
	} else {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}

	if r.Method == http.MethodPost {
		var userInput entities.UserInput

		userInput.Username = r.FormValue("username")
		userInput.Password = r.FormValue("password")

		// check username and password ============
		var user entities.User
		usermodel.CheckUsername(&user, "username", userInput.Username)

		var message error
		if user.Username == "" {
			message = errors.New("Username and password doesn't match!")
		} else {
			errPass := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(userInput.Password))
			if errPass != nil {
				message = errors.New("Username and password doesn't match!")
			}
		}
		if message != nil {
			data := map[string]any{
				"error": message,
			}
			temp, _ := template.ParseFiles("views/auth/login.html")
			temp.Execute(w, data)
		} else {
			// set session ============
			session, _ := config.Store.Get(r, config.SESSION_ID)
			session.Values["loggedIn"] = true
			session.Values["fullname"] = user.Fullname
			session.Values["username"] = user.Username

			session.Save(r, w)
			http.Redirect(w, r, "/", http.StatusSeeOther)
		}
	}
}

func Logout(w http.ResponseWriter, r *http.Request) {
	session, _ := config.Store.Get(r, config.SESSION_ID)
	// set session loggedIn to false
	// session.Values["loggedIn"] = false
	// another way delete session
	session.Options.MaxAge = -1
	session.Save(r, w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func Register(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		temp, err := template.ParseFiles("views/auth/register.html")
		if err != nil {
			panic(err)
		}
		temp.Execute(w, nil)
	}

	if r.Method == http.MethodPost {
		var user entities.User
		// set password hashed
		user.Fullname = r.FormValue("fullname")
		user.Username = r.FormValue("username")
		user.Email = r.FormValue("email")
		user.Password = r.FormValue("password")
		user.ConfirmPass = r.FormValue("confirm_pass")
		user.CreatedAt = time.Now()

		errMessages := make(map[string]any)

		if user.Fullname == "" {
			errMessages["fullname"] = "Fullname is required!"
		}
		if user.Username == "" {
			errMessages["username"] = "Username is required!"
		}
		if user.Email == "" {
			errMessages["email"] = "Email is required!"
		}
		if user.Password == "" {
			errMessages["password"] = "Password is required!"
		}
		if user.ConfirmPass == "" {
			errMessages["confirm_pass"] = "Confirm password is required!"
		} else {
			if user.ConfirmPass != user.Password {
				errMessages["confirm_pass"] = "Cofirm password doesn't match!"
			}
		}

		if len(errMessages) > 0 {
			data := map[string]any{
				"validation": errMessages,
			}
			temp, err := template.ParseFiles("views/auth/register.html")
			if err != nil {
				panic(err)
			}
			temp.Execute(w, data)
		} else {

			if ok := usermodel.Register(user); !ok {
				http.Redirect(w, r, "/register", http.StatusSeeOther)
			}
			http.Redirect(w, r, "/login", http.StatusSeeOther)
		}
	}
}
