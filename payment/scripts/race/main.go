// Fires concurrent Pay requests at the running dev server to show whether one order can be paid twice...
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
)

func main() {
	base := flag.String("url", "http://127.0.0.1:8000", "dev server")
	dsn := flag.String("db", "postgres://payment:secret@127.0.0.1:5433/payment?sslmode=disable", "database")
	n := flag.Int("n", 10, "concurrent requests")
	flag.Parse()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, *dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)

	var orderID int64
	err = conn.QueryRow(ctx, `insert into orders (user_id, amount, currency, created_at, updated_at)
		select id, 100000, 'VND', now(), now() from users where email = 'test@example.com'
		returning id`).Scan(&orderID)
	if err != nil {
		log.Fatal(err)
	}

	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	login := url.Values{"email": {"test@example.com"}, "password": {"password"}}
	if status := post(client, *base, "/login", login); !strings.HasPrefix(status, "30") {
		log.Fatalf("login failed: %s", status)
	}

	// Freeze the session after login so every request carries the same cookies, like one tab double-clicking...
	u, _ := url.Parse(*base)
	frozen, _ := cookiejar.New(nil)
	frozen.SetCookies(u, client.Jar.Cookies(u))
	client = &http.Client{CheckRedirect: client.CheckRedirect}
	cookies := frozen.Cookies(u)

	statuses := make([]string, *n)
	var wg sync.WaitGroup
	for i := range *n {
		wg.Go(func() { statuses[i] = pay(client, *base, orderID, cookies) })
	}
	wg.Wait()

	var paid int
	err = conn.QueryRow(ctx, "select count(*) from payments where order_id = $1 and status = 'succeeded'", orderID).Scan(&paid)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("order %d, %d concurrent pays, \n  %s\n", orderID, *n, strings.Join(statuses, "\n  "))
	fmt.Printf("succeeded payments: %d (want 1)\n", paid)
	if paid != 1 {
		os.Exit(1)
	}
}

// The XSRF-TOKEN cookie is refreshed on every response, so it is read right before each write.
func post(client *http.Client, base, path string, form url.Values) string {
	u, _ := url.Parse(base)
	if len(client.Jar.Cookies(u)) == 0 {
		resp, err := client.Get(base + "/login")
		if err != nil {
			log.Fatal(err)
		}
		resp.Body.Close()
	}

	req, _ := http.NewRequest(http.MethodPost, base+path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-XSRF-TOKEN", xsrf(client.Jar.Cookies(u)))
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	resp.Body.Close()

	return fmt.Sprintf("%d %s", resp.StatusCode, resp.Header.Get("Location"))
}

func pay(client *http.Client, base string, orderID int64, cookies []*http.Cookie) string {
	req, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/orders/%d/payments", base, orderID), nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	req.Header.Set("X-XSRF-TOKEN", xsrf(cookies))
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	resp.Body.Close()

	return fmt.Sprintf("%d %s", resp.StatusCode, resp.Header.Get("Location"))
}

func xsrf(cookies []*http.Cookie) string {
	for _, c := range cookies {
		if c.Name == "XSRF-TOKEN" {
			token, _ := url.QueryUnescape(c.Value)
			return token
		}
	}

	return ""
}
