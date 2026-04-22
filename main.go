package main

import (
        "encoding/json"
        "fmt"
        "log"
        "net/http"
        "time"
)

const (
        baseURL  = "http://IP:8074"
        username = "FELHASZNALO"
        password = "JELSZO"
)
const html = `
<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8">
<title>Next Ring</title>

<style>
body {
        margin:0;
        height:100vh;
        display:flex;
        justify-content:center;
        align-items:center;
        font-family:Arial;
        color:white;
        overflow:hidden;

        background: linear-gradient(270deg,#6a00ff,#0011ff);
        background-size:400% 400%;
        animation: bg 10s ease infinite;
}

@keyframes bg {
        0%{background-position:0% 50%}
        50%{background-position:100% 50%}
        100%{background-position:0% 50%}
}

#t {
        font-size:150px;
        font-weight:900;
        text-shadow:0 0 30px rgba(255,255,255,0.6);
        transition: transform 0.15s ease;
}
</style>
</head>

<body>

<div id="t">--:--:--</div>

<script>
const el = document.getElementById("t");

async function update() {
        try {
                const res = await fetch("/api", { cache: "no-store" });
                const data = await res.json();

                if (data.countdown) {
                        el.textContent = data.countdown;

                        el.style.transform = "scale(1.08)";
                        setTimeout(() => el.style.transform = "scale(1)", 120);
                }
        } catch (e) {
                console.log("error", e);
        }
}

setInterval(update, 1000);
update();
</script>

</body>
</html>
`
type StatusResponse struct {
        Countdown string `json:"countdown"`
}

func getStatus() (*StatusResponse, error) {
        req, _ := http.NewRequest("GET", baseURL+"/api/status", nil)
        req.SetBasicAuth(username, password)

        client := &http.Client{Timeout: 5 * time.Second}
        resp, err := client.Do(req)
        if err != nil {
                return nil, err
        }
        defer resp.Body.Close()

        var s StatusResponse
        err = json.NewDecoder(resp.Body).Decode(&s)
        return &s, err
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Cache-Control", "no-store")

        status, err := getStatus()
        if err != nil {
                http.Error(w, err.Error(), 500)
                return
        }

        json.NewEncoder(w).Encode(status)
}

func main() {
        http.HandleFunc("/api", statusHandler)

        http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
                w.Header().Set("Content-Type", "text/html")
                fmt.Fprint(w, html)
        })

        log.Println("UI running on :2233")
        log.Fatal(http.ListenAndServe(":2233", nil))
}
