package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os/exec"
	"strings"
)

type module struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Sample      string `json:"sample"`
}

type appConfig struct {
	Name        string   `json:"name"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Modules     []module `json:"modules"`
}

var cfg = appConfig{
	Name:        "statsuite",
	Title:       "StatSuite — Descriptive Analytics Studio",
	Description: "A complete descriptive analytics workspace: distributions, quartiles, entropy and time-series smoothing in one dashboard.",
	Modules: []module{
		{ID: "summary", Label: "Descriptive summary", Description: "Count, mean, median, variance, stddev, range", Sample: "1\n2\n3\n4\n5\n6\n7\n8\n9\n10"},
		{ID: "quartiles", Label: "Quartiles and outliers", Description: "Q1, median, Q3, IQR and 1.5xIQR outliers", Sample: "1\n2\n3\n4\n5\n6\n7\n8\n9\n10"},
		{ID: "histogram", Label: "Histogram", Description: "Ten-bin ASCII frequency distribution", Sample: "1\n2\n3\n4\n5\n6\n7\n8\n9\n10"},
		{ID: "entropy", Label: "Categorical entropy", Description: "Shannon entropy in bits for label lists", Sample: "cat\ndog\ncat\nbird\ndog\ncat\ncat"},
		{ID: "timeseries", Label: "Time-series smoother", Description: "Moving average and linear trend slope", Sample: "1\n2\n3\n4\n5\n6\n7\n8\n9\n10"},
	},
}

func moduleByID(id string) (module, bool) {
	for _, item := range cfg.Modules {
		if item.ID == id {
			return item, true
		}
	}
	return module{}, false
}

func dashboardHTML() string {
	var builder strings.Builder
	builder.WriteString("<!doctype html><html><head><meta charset='utf-8'><title>")
	builder.WriteString(cfg.Title)
	builder.WriteString("</title><style>")
	builder.WriteString(`body{margin:0;font-family:Segoe UI,Arial,sans-serif;background:#0b1620;color:#e6eef5}
header{padding:22px 32px;background:#12283a;border-bottom:1px solid #23465e}
h1{margin:0;font-size:26px;color:#4fd1c5}p.sub{margin:6px 0 0;color:#9fb6c8}
main{display:flex;gap:24px;padding:24px 32px}
aside{width:250px;background:#102131;border-radius:10px;padding:14px}
aside h2{font-size:14px;color:#7fa3bd;text-transform:uppercase;letter-spacing:1px}
select,textarea,button{width:100%;box-sizing:border-box;margin-top:10px}
select,textarea{background:#0b1620;color:#e6eef5;border:1px solid #2b4a60;border-radius:6px;padding:10px}
textarea{height:340px;font-family:Consolas,monospace;font-size:13px}
button{background:#2c9c8f;color:white;border:0;border-radius:6px;padding:11px;cursor:pointer;font-weight:600}
button.secondary{background:#22506a;margin-top:8px}
section{flex:1;background:#102131;border-radius:10px;padding:18px}
pre{white-space:pre-wrap;background:#08131d;border:1px solid #23465e;border-radius:6px;padding:14px;min-height:380px;color:#bfe9df}
small{color:#7fa3bd}`)
	builder.WriteString("</style></head><body><header><h1>")
	builder.WriteString(cfg.Title)
	builder.WriteString("</h1><p class='sub'>")
	builder.WriteString(cfg.Description)
	builder.WriteString(" &nbsp;|&nbsp; S M Nazmuz Sakib · sakibpedia@gmail.com</p></header><main><aside><h2>Analysis modules</h2><select id='module' onchange='loadSample()'>")
	for _, item := range cfg.Modules {
		builder.WriteString("<option value='" + item.ID + "'>" + item.Label + "</option>")
	}
	builder.WriteString("</select><small id='hint'></small><button onclick='run()'>Run analysis</button><button class='secondary' onclick='report()'>Open report</button></aside><section><h2>Input data</h2><textarea id='data'></textarea><h2>Result</h2><pre id='result'>Ready.</pre></section></main><script>")
	builder.WriteString(`const mods = `)
	builder.WriteString(toJSON(cfg.Modules))
	builder.WriteString(`;
function current(){ return mods.find(m => m.id === document.getElementById('module').value); }
function loadSample(){ const m=current(); document.getElementById('data').value=m.sample; document.getElementById('hint').textContent=m.description; document.getElementById('result').textContent='Ready.'; }
function payload(){ return {module:document.getElementById('module').value, data:document.getElementById('data').value}; }
async function run(){ const r=await fetch('/api/analyze',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(payload())}); const j=await r.json(); document.getElementById('result').textContent = j.error ? ('Error: '+j.error) : JSON.stringify(j.result,null,2); }
function report(){ const form=document.createElement('form'); form.method='POST'; form.action='/api/report'; form.target='_blank'; for(const [k,v] of Object.entries(payload())){ const i=document.createElement('input'); i.type='hidden'; i.name=k; i.value=v; form.appendChild(i); } document.body.appendChild(form); form.submit(); form.remove(); }
loadSample();
`)
	builder.WriteString("</script></body></html>")
	return builder.String()
}

type request struct {
	Module string `json:"module"`
	Data   string `json:"data"`
}

func handleAnalyze(w http.ResponseWriter, r *http.Request) {
	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	result, err := analyze(req.Module, req.Data)
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		json.NewEncoder(w).Encode(map[string]any{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"result": result})
}

func handleReport(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	result, err := analyze(r.FormValue("module"), r.FormValue("data"))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, "<html><body style='font-family:Segoe UI;margin:40px;background:#f6f8fa'><h1>%s</h1>", cfg.Title)
	fmt.Fprintf(w, "<p><small>%s · S M Nazmuz Sakib · sakibpedia@gmail.com</small></p>", cfg.Description)
	if err != nil {
		fmt.Fprintf(w, "<h2 style='color:#b00'>Error</h2><p>%s</p>", err.Error())
	} else {
		fmt.Fprintf(w, "<h2>Analysis result</h2><pre style='background:#fff;padding:16px;border:1px solid #ddd'>%s</pre>", toJSON(result))
	}
	fmt.Fprint(w, "</body></html>")
}

func main() {
	port := flag.String("port", "8765", "local port")
	openBrowser := flag.Bool("open", false, "open the dashboard in the default browser")
	flag.Parse()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, dashboardHTML())
	})
	http.HandleFunc("/api/analyze", handleAnalyze)
	http.HandleFunc("/api/report", handleReport)
	http.HandleFunc("/api/modules", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(cfg.Modules)
	})

	url := "http://127.0.0.1:" + *port
	fmt.Println(cfg.Title)
	fmt.Println("Dashboard:", url)
	fmt.Println("Press Ctrl+C to stop.")
	if *openBrowser {
		_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	}
	if err := http.ListenAndServe("127.0.0.1:"+*port, nil); err != nil {
		fmt.Println("server error:", err)
	}
}
