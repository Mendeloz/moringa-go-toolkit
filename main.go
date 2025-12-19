package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

var jokes = []string{
	"Why did the programmer quit his job? Because he didn't get arrays.",
	"Why do Java developers wear glasses? Because they don't C#.",
	"I would tell you a UDP joke, but you might not get it.",
	"Go is fast because it never waits in line 🚀",
}

var chatbotResponses = map[string]string{
	"hi":          "Hello! 👋 Welcome to the Go Fun Server!",
	"hello":       "Hey there! 😄",
	"how are you": "I'm compiled and running smoothly ⚡",
	"joke":        "Click the Joke button 😂",
	"time":        "Click the Time button ⏰",
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	html := `
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<title>Go Fun Toolkit</title>
<style>
body {
	margin:0;
	height:100vh;
	display:flex;
	justify-content:center;
	align-items:center;
	font-family:Arial, sans-serif;
	background: linear-gradient(-45deg,#667eea,#764ba2,#ff6b6b,#1dd3b0);
	background-size:400% 400%;
	animation: gradient 12s ease infinite;
	color:white;
}
@keyframes gradient {
	0%{background-position:0% 50%;}
	50%{background-position:100% 50%;}
	100%{background-position:0% 50%;}
}
.card {
	background: rgba(255,255,255,0.15);
	backdrop-filter: blur(12px);
	padding:40px;
	border-radius:20px;
	text-align:center;
	width:380px;
}
h1 { margin-bottom:10px; }
.rocket {
	font-size:3rem;
	animation: float 2s ease-in-out infinite;
}
@keyframes float {
	0%,100%{transform:translateY(0);}
	50%{transform:translateY(-15px);}
}
button {
	margin:6px;
	padding:10px 18px;
	border:none;
	border-radius:20px;
	background:#ff6b6b;
	color:white;
	cursor:pointer;
}
input {
	padding:8px;
	border-radius:15px;
	border:none;
	width:65%;
}
#chatbox {
	margin-top:10px;
	height:130px;
	overflow-y:auto;
	text-align:left;
	font-size:0.9rem;
}
.bubble {
	background: rgba(255,255,255,0.2);
	padding:6px 10px;
	border-radius:12px;
	margin:5px 0;
}
</style>
</head>
<body>
<div class="card">
	<h1>Hello World from Go! 👋</h1>
	<div class="rocket">🚀</div>
	<p>Beginner’s Go Toolkit • Moringa AI</p>

	<button onclick="tellJoke()">😂 Joke</button>
	<button onclick="getTime()">⏰ Time</button>

	<div style="margin-top:10px;">
		<input id="userInput" placeholder="Say hi...">
		<button onclick="sendMessage()">🤖</button>
	</div>

	<div id="chatbox"></div>
</div>

<script>
function tellJoke(){
	fetch("/joke").then(r=>r.json()).then(d=>alert(d.joke));
}
function getTime(){
	fetch("/time").then(r=>r.json()).then(d=>alert("Server time: "+d.time));
}
function sendMessage(){
	const input = userInput.value;
	if(!input.trim()) return;

	fetch("/chat?msg="+encodeURIComponent(input))
	.then(r=>r.json())
	.then(d=>{
		chatbox.innerHTML += "<div class='bubble'><b>You:</b> "+input+"</div>";
		chatbox.innerHTML += "<div class='bubble'><b>Bot:</b> "+d.response+"</div>";
		chatbox.scrollTop = chatbox.scrollHeight;
		userInput.value="";
	});
}
</script>
</body>
</html>
`
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

func jokeHandler(w http.ResponseWriter, r *http.Request) {
	rand.Seed(time.Now().UnixNano())
	j := jokes[rand.Intn(len(jokes))]
	json.NewEncoder(w).Encode(map[string]string{"joke": j})
}

func timeHandler(w http.ResponseWriter, r *http.Request) {
	now := time.Now().Format("Mon Jan 2 15:04:05 2006")
	json.NewEncoder(w).Encode(map[string]string{"time": now})
}

func chatHandler(w http.ResponseWriter, r *http.Request) {
	msg := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("msg")))
	resp, ok := chatbotResponses[msg]
	if !ok {
		resp = "🤔 Try: hi, hello, joke, time"
	}
	json.NewEncoder(w).Encode(map[string]string{"response": resp})
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/joke", jokeHandler)
	http.HandleFunc("/time", timeHandler)
	http.HandleFunc("/chat", chatHandler)

	fmt.Println("✅ Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
