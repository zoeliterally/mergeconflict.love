package main

import (
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(htmlPage))
	})
	http.ListenAndServe(":8080", nil)
}

const htmlPage = `<!DOCTYPE html>
<html lang="de">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>mergeconflict.love</title>
	<style>
		* { margin: 0; padding: 0; box-sizing: border-box; }
		body {
			font-family: 'Courier New', monospace;
			background: #0d1117;
			color: #c9d1d9;
			line-height: 1.6;
			min-height: 100vh;
			display: flex;
			align-items: center;
			justify-content: center;
			padding: 20px;
		}
		.container {
			max-width: 800px;
			width: 100%;
			background: #161b22;
			border: 1px solid #30363d;
			border-radius: 6px;
			padding: 40px;
			box-shadow: 0 8px 32px rgba(0,0,0,0.3);
		}
		.header {
			border-bottom: 1px solid #30363d;
			padding-bottom: 20px;
			margin-bottom: 30px;
		}
		h1 {
			color: #58a6ff;
			font-size: 2em;
			margin-bottom: 10px;
		}
		.subtitle {
			color: #8b949e;
			font-size: 0.9em;
		}
		.merge-section {
			margin: 30px 0;
			padding: 20px;
			background: #0d1117;
			border-left: 3px solid #f85149;
			border-radius: 4px;
		}
		.merge-section.accept {
			border-left-color: #3fb950;
		}
		.code-block {
			background: #0d1117;
			padding: 15px;
			border-radius: 4px;
			margin: 15px 0;
			font-size: 0.9em;
			overflow-x: auto;
		}
		.line {
			margin: 5px 0;
		}
		.comment { color: #6e7681; }
		.string { color: #a5d6ff; }
		.keyword { color: #ff7b72; }
		.function { color: #d2a8ff; }
		.operator { color: #79c0ff; }
		.person {
			display: inline-block;
			padding: 5px 10px;
			background: #21262d;
			border-radius: 3px;
			margin: 0 5px;
		}
		.footer {
			margin-top: 40px;
			padding-top: 20px;
			border-top: 1px solid #30363d;
			text-align: center;
			color: #6e7681;
			font-size: 0.85em;
		}
		.heart { color: #f85149; }
		@media (max-width: 600px) {
			.container { padding: 20px; }
			h1 { font-size: 1.5em; }
		}
	</style>
</head>
<body>
	<div class="container">
		<div class="header">
			<h1>mergeconflict.love</h1>
			<div class="subtitle">// Zoe & Michael</div>
		</div>

		<div class="merge-section">
			<div class="code-block">
				<div class="line"><span class="comment">// Two branches, one destination</span></div>
				<div class="line"><span class="keyword">const</span> <span class="function">life</span> = {</div>
				<div class="line">  <span class="string">branch1</span>: <span class="person">Zoe</span>,</div>
				<div class="line">  <span class="string">branch2</span>: <span class="person">Michael</span>,</div>
				<div class="line">  <span class="string">status</span>: <span class="string">'merged'</span> <span class="operator"><<<<<<< HEAD</span></div>
				<div class="line">};</div>
			</div>
		</div>

		<div class="merge-section accept">
			<div class="code-block">
				<div class="line"><span class="comment">// Conflict resolved with love</span></div>
				<div class="line"><span class="keyword">git</span> <span class="function">merge</span> <span class="string">--strategy=love</span></div>
				<div class="line"><span class="string">✓</span> <span class="string">Auto-merged</span> <span class="string">mergeconflict.love</span></div>
				<div class="line"><span class="string">✓</span> <span class="string">No conflicts</span></div>
				<div class="line"><span class="operator">>>>>>>> main</span></div>
			</div>
		</div>

		<div class="merge-section">
			<div class="code-block">
				<div class="line"><span class="comment">// About us</span></div>
				<div class="line"><span class="keyword">function</span> <span class="function">about</span>() {</div>
				<div class="line">  <span class="keyword">return</span> {</div>
				<div class="line">    <span class="string">type</span>: <span class="string">'nerds'</span>,</div>
				<div class="line">    <span class="string">hobbies</span>: [<span class="string">'code'</span>, <span class="string">'coffee'</span>, <span class="string">'cats'</span>],</div>
				<div class="line">    <span class="string">status</span>: <span class="string">'available for adventures'</span></div>
				<div class="line">  };</div>
				<div class="line">}</div>
			</div>
		</div>

		<div class="footer">
			<div>Made with <span class="heart">♥</span> and <span class="keyword">git</span></div>
			<div style="margin-top: 10px; font-size: 0.8em;">mergeconflict.love</div>
		</div>
	</div>
</body>
</html>`
