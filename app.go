package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"time"
)

type processRequest struct {
	Action string `json:"action"`
	Text   string `json:"text"`
	Source string `json:"source"`
}

type segment struct {
	Index  int    `json:"index"`
	Title  string `json:"title"`
	Label  string `json:"label"`
	Color  string `json:"color"`
	Source string `json:"source"`
	Note   string `json:"note"`
	Text   string `json:"text"`
}

type stats struct {
	Segments       int `json:"segments"`
	CleanLines     int `json:"cleanLines"`
	Duplicates     int `json:"duplicates"`
	NeedsReview    int `json:"needsReview"`
	DetectedTitles int `json:"detectedTitles"`
}

type processResponse struct {
	Message    string    `json:"message"`
	CleanText  string    `json:"cleanText"`
	ExportText string    `json:"exportText"`
	Segments   []segment `json:"segments"`
	Stats      stats     `json:"stats"`
}

const defaultAddress = ":8080"

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", pageHandler)
	mux.HandleFunc("/api/process", processHandler)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	address := os.Getenv("ADDR")
	if address == "" {
		address = defaultAddress
	}

	url := "http://localhost" + address
	log.Printf("Tool dang chay tai %s", url)
	go openBrowser(url)

	if err := http.ListenAndServe(address, mux); err != nil {
		log.Fatal(err)
	}
}

func pageHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(pageHTML))
}

func processHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "chi ho tro POST", http.StatusMethodNotAllowed)
		return
	}

	var req processRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON khong hop le", http.StatusBadRequest)
		return
	}

	text := strings.TrimSpace(req.Text)
	if text == "" {
		text = sampleText
	}
	source := strings.TrimSpace(req.Source)
	if source == "" {
		source = "du-lieu-demo.txt"
	}

	clean, st := cleanText(text)
	segments := makeSegments(clean, source)
	message := "Da xu ly du lieu mau. Ban co the dan noi dung that vao o ben trai."

	switch strings.ToLower(strings.TrimSpace(req.Action)) {
	case "load":
		message = "Da nap du lieu mau de anh test nhanh."
	case "clean":
		message = fmt.Sprintf("Da lam sach: giu %d dong, bo %d dong trung/lung tung.", st.CleanLines, st.Duplicates)
	case "split":
		message = fmt.Sprintf("Da chia thanh %d doan co nhan dien nhan.", len(segments))
	case "mix":
		sortSegments(segments)
		for i := range segments {
			segments[i].Index = i + 1
			segments[i].Title = fmt.Sprintf("%d.%d - %s", (i/3)+1, (i%3)+1, segments[i].Title)
		}
		message = "Da tron co cau truc: mo dau, so lieu, y kien bo sung, canh bao."
	case "export":
		sortSegments(segments)
		message = "Da tao ban ghi chu san sang tai ve."
	default:
		message = "Da quet va nhan dien noi dung."
	}

	resp := processResponse{
		Message:    message,
		CleanText:  clean,
		ExportText: buildExport(segments, source, st),
		Segments:   segments,
		Stats:      st,
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "khong the tra ket qua", http.StatusInternalServerError)
	}
}

func cleanText(input string) (string, stats) {
	lines := strings.Split(input, "\n")
	seen := map[string]bool{}
	var cleaned []string
	duplicates := 0

	for _, line := range lines {
		line = strings.TrimSpace(strings.Join(strings.Fields(line), " "))
		if line == "" {
			continue
		}
		key := strings.ToLower(line)
		if seen[key] {
			duplicates++
			continue
		}
		seen[key] = true
		cleaned = append(cleaned, line)
	}

	text := strings.Join(cleaned, "\n")
	segments := makeSegments(text, "du-lieu-demo.txt")
	st := stats{CleanLines: len(cleaned), Duplicates: duplicates, Segments: len(segments)}
	for _, seg := range segments {
		if seg.Color == "red" || seg.Color == "amber" {
			st.NeedsReview++
		}
		if looksLikeTitle(seg.Text) {
			st.DetectedTitles++
		}
	}
	return text, st
}

func makeSegments(text, source string) []segment {
	lines := strings.Split(text, "\n")
	var chunks []string
	var current []string

	flush := func() {
		if len(current) == 0 {
			return
		}
		chunks = append(chunks, strings.Join(current, "\n"))
		current = nil
	}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			flush()
			continue
		}
		if looksLikeTitle(line) && len(current) > 0 {
			flush()
		}
		current = append(current, line)
		if len(strings.Join(current, " ")) > 360 {
			flush()
		}
	}
	flush()

	if len(chunks) == 0 {
		chunks = []string{"Chua co du lieu. Hay dan van ban hoac bam Hut du lieu de nap mau."}
	}

	segments := make([]segment, 0, len(chunks))
	for i, chunk := range chunks {
		segments = append(segments, classifySegment(i+1, chunk, source))
	}
	return segments
}

func classifySegment(index int, text, source string) segment {
	lower := strings.ToLower(text)
	seg := segment{
		Index:  index,
		Title:  firstTitle(text, index),
		Label:  "Doan sach",
		Color:  "green",
		Source: source,
		Note:   "Noi dung da chuan hoa khoang trang va giu nguon goc.",
		Text:   text,
	}

	switch {
	case containsAny(lower, "loi", "lỗi", "error", "bug", "mat tieu de", "mất tiêu đề", "lech dong", "lệch dòng", "canh bao", "cảnh báo"):
		seg.Label = "Canh bao"
		seg.Color = "red"
		seg.Note = "Can xem lai vi co dau hieu loi, lech dong hoac thieu tieu de."
	case containsAny(lower, "trung", "xem lai", "xem lại", "bo sung", "bổ sung", "phu luc", "phụ lục", "team"):
		seg.Label = "Can xem lai"
		seg.Color = "amber"
		seg.Note = "Noi dung co the la y kien bo sung, trung y hoac can dua vao phu luc."
	case containsAny(lower, "mo dau", "mở đầu", "tong quan", "tổng quan", "tieu de", "tiêu đề", "muc luc", "mục lục"):
		seg.Label = "Cau truc chinh"
		seg.Color = "blue"
		seg.Note = "Phu hop dat dau tai lieu hoac lam khung cau truc."
	case containsAny(lower, "kpi", "so lieu", "số liệu", "thang 3", "tháng 3", "thang 4", "tháng 4", "%"):
		seg.Label = "So lieu"
		seg.Color = "green"
		seg.Note = "Co so lieu/ky bao cao, nen giu gan nguon de de doi chieu."
	}

	return seg
}

func sortSegments(segments []segment) {
	sort.SliceStable(segments, func(i, j int) bool {
		return priority(segments[i].Color) < priority(segments[j].Color)
	})
}

func priority(color string) int {
	switch color {
	case "blue":
		return 1
	case "green":
		return 2
	case "amber":
		return 3
	case "red":
		return 4
	default:
		return 5
	}
}

func buildExport(segments []segment, source string, st stats) string {
	var b strings.Builder
	b.WriteString("BAN GHI CHU DA LAM SACH\n")
	b.WriteString("========================\n")
	b.WriteString("Nguon: " + source + "\n")
	b.WriteString(fmt.Sprintf("Tong: %d doan | Dong sach: %d | Trung/lap: %d | Can xem lai: %d\n\n", st.Segments, st.CleanLines, st.Duplicates, st.NeedsReview))
	for _, seg := range segments {
		b.WriteString(fmt.Sprintf("[%02d] %s - %s\n", seg.Index, strings.ToUpper(seg.Label), seg.Title))
		b.WriteString("Nguon: " + seg.Source + "\n")
		b.WriteString("Ghi chu: " + seg.Note + "\n")
		b.WriteString(seg.Text + "\n\n")
	}
	return b.String()
}

func firstTitle(text string, index int) string {
	line := strings.TrimSpace(strings.Split(text, "\n")[0])
	line = strings.Trim(line, "[]-–—: ")
	if len([]rune(line)) > 64 {
		runes := []rune(line)
		line = string(runes[:64]) + "..."
	}
	if line == "" {
		return fmt.Sprintf("Doan %d", index)
	}
	return line
}

func looksLikeTitle(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return false
	}
	lower := strings.ToLower(trimmed)
	return strings.HasPrefix(trimmed, "#") ||
		strings.HasPrefix(trimmed, "[") ||
		strings.HasPrefix(lower, "phan ") ||
		strings.HasPrefix(lower, "phần ") ||
		strings.HasPrefix(lower, "muc ") ||
		strings.HasPrefix(lower, "mục ") ||
		strings.HasPrefix(lower, "mo dau") ||
		strings.HasPrefix(lower, "mở đầu") ||
		strings.HasPrefix(lower, "so lieu") ||
		strings.HasPrefix(lower, "số liệu") ||
		strings.HasPrefix(lower, "y kien") ||
		strings.HasPrefix(lower, "ý kiến") ||
		strings.HasPrefix(lower, "canh bao") ||
		strings.HasPrefix(lower, "cảnh báo") ||
		strings.HasPrefix(lower, "bao cao") ||
		strings.HasPrefix(lower, "báo cáo") ||
		strings.HasSuffix(trimmed, ":")
}

func containsAny(text string, words ...string) bool {
	for _, word := range words {
		if strings.Contains(text, word) {
			return true
		}
	}
	return false
}

func openBrowser(url string) {
	time.Sleep(400 * time.Millisecond)
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

const sampleText = `MỞ ĐẦU - Tháng 3
Báo cáo tháng 3 tập trung vào việc rà soát nguồn dữ liệu, chuẩn hóa tên file và giữ lại các phần có tiêu đề rõ ràng.
Báo cáo tháng 3 tập trung vào việc rà soát nguồn dữ liệu, chuẩn hóa tên file và giữ lại các phần có tiêu đề rõ ràng.

SỐ LIỆU - Tháng 4
KPI tháng 4 đạt 82%, tăng 11% so với tháng 3. Các dòng số liệu cần đứng sau phần mở đầu để người đọc dễ đối chiếu.

Ý KIẾN TEAM A
Team A đề xuất chuyển phần ghi chú trùng ý sang phụ lục, chỉ giữ kết luận chính trong thân bài.

CẢNH BÁO
Một đoạn bị mất tiêu đề, có dấu hiệu lệch dòng và cần xem lại trước khi xuất bản.`

const pageHTML = `<!DOCTYPE html>
<html lang="vi">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Tool Trộn - Làm Sạch & Xuất Dữ Liệu</title>
<style>
:root {
  --color-brand-primary: #202124;
  --color-brand-secondary: #0F7FFF;
  --color-bg-page: #FFFFFF;
  --color-bg-surface: #FAFAFA;
  --color-bg-subtle: #F5F7FB;
  --color-text-primary: #232425;
  --color-text-secondary: #606366;
  --color-text-tertiary: #909499;
  --color-text-on-brand: #FFFFFF;
  --color-success: #10B981;
  --color-warning: #F59E0B;
  --color-error: #EF4444;
  --color-info: #3B82F6;
  --color-border-default: #E6E8EC;
  --color-border-strong: #D0D3D8;
  --space-8: 8px; --space-12: 12px; --space-16: 16px; --space-20: 20px; --space-24: 24px;
  --text-h2: 28px; --text-h3: 22px; --text-h4: 18px; --text-small: 14px;
  --radius-8: 8px; --radius-12: 12px;
  --shadow-sm: 0 1px 2px rgba(0,0,0,0.05);
  --shadow-md: 0 8px 22px rgba(15,23,42,0.08);
  --shadow-lg: 0 24px 60px rgba(15,23,42,0.18);
  --chat-font: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
}
html, body {
  margin: 0; padding: 0;
  background:
    radial-gradient(circle at top left, rgba(15, 127, 255, .13), transparent 34rem),
    linear-gradient(180deg, #fff 0%, #f8fbff 100%);
  box-sizing: border-box;
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", "Roboto", "Inter", Arial, system-ui, sans-serif;
  color: var(--color-text-primary);
}
*, *::before, *::after { box-sizing: inherit; }
.wrap { max-width: 1120px; margin: 0 auto; padding: 28px 16px 96px; }
.hero {
  display: grid; grid-template-columns: auto 1fr; align-items: center; gap: var(--space-16);
  margin-bottom: var(--space-20); padding: 18px;
  background: rgba(255,255,255,.82); border: 1px solid rgba(230,232,236,.9);
  border-radius: 22px; box-shadow: var(--shadow-md); backdrop-filter: blur(12px);
}
.icon {
  width: 60px; height: 60px; border-radius: 18px;
  background: linear-gradient(135deg, #202124, #0F7FFF);
  color: #fff; display: flex; align-items: center; justify-content: center;
  font-size: 28px; font-weight: 800;
}
.title { font-size: var(--text-h2); font-weight: 800; line-height: 1.15; letter-spacing: -.02em; }
.sub { font-size: var(--text-small); color: var(--color-text-secondary); margin-top: 6px; }
.status-pill {
  display: inline-flex; align-items: center; gap: 8px; margin-top: 10px;
  padding: 7px 10px; border-radius: 999px; background: #ecfdf5; color: #047857;
  font-size: 13px; font-weight: 700;
}
.dot { width: 8px; height: 8px; border-radius: 999px; background: var(--color-success); box-shadow: 0 0 0 4px rgba(16,185,129,.15); }
.grid { display: grid; grid-template-columns: minmax(0, 1.35fr) minmax(300px, .75fr); gap: var(--space-16); }
.stack { display: flex; flex-direction: column; gap: var(--space-16); }
.card {
  background: rgba(255,255,255,.92);
  border: 1px solid var(--color-border-default);
  border-radius: 18px; padding: var(--space-20); box-shadow: var(--shadow-sm);
}
.card h3 {
  margin: 0 0 var(--space-12) 0; font-size: var(--text-h4);
  display: flex; align-items: center; gap: 8px;
}
.label { font-size: var(--text-small); font-weight: 700; margin-bottom: 6px; display: block; }
.source-row { display: grid; grid-template-columns: 1fr auto; gap: 8px; }
.text-input, .textarea {
  border: 1px solid var(--color-border-default); border-radius: 12px;
  padding: 12px; background: #fff; width: 100%; font: inherit; outline: none;
}
.textarea { min-height: 190px; resize: vertical; line-height: 1.55; }
.text-input:focus, .textarea:focus { border-color: var(--color-brand-secondary); box-shadow: 0 0 0 4px rgba(15,127,255,.1); }
.btn {
  border: none; border-radius: 12px; padding: 11px 16px; font-weight: 800; cursor: pointer;
  font-size: 14px; transition: transform .15s ease, box-shadow .15s ease, opacity .15s ease;
}
.btn:hover:not(:disabled) { transform: translateY(-1px); box-shadow: var(--shadow-md); }
.btn:disabled { opacity: .55; cursor: not-allowed; }
.btn.primary { background: var(--color-brand-primary); color: var(--color-text-on-brand); }
.btn.success { background: var(--color-success); color: #fff; }
.btn.warn { background: var(--color-warning); color: #111; }
.btn.info { background: var(--color-info); color: #fff; }
.btn.danger { background: var(--color-error); color: #fff; }
.btn.ghost { background: #fff; color: var(--color-text-primary); border: 1px solid var(--color-border-default); }
.tagbar { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 10px; }
.tag {
  padding: 6px 10px; border-radius: 999px; font-size: 12px; font-weight: 800;
  border: 1px solid var(--color-border-default); background: var(--color-bg-subtle);
}
.tag.m3 { background: #eaf4ff; border-color: #0F7FFF; color: #0759b6; }
.tag.m4 { background: #e9fbf4; border-color: #10B981; color: #067a55; }
.tag.m5 { background: #fff7e6; border-color: #F59E0B; color: #9a5b00; }
.tag.team { background: #edf3ff; border-color: #3B82F6; color: #1d4ed8; }
.tag.err { background: #fff0f0; border-color: #EF4444; color: #b91c1c; }
.actions { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; margin-top: 12px; }
.preview {
  border: 1px dashed var(--color-border-strong); border-radius: var(--radius-12);
  padding: 12px; margin-top: var(--space-12); background: #fff; min-height: 170px;
}
.line {
  padding: 10px 12px; border-left: 4px solid var(--color-border-default);
  background: var(--color-bg-subtle); margin-bottom: 8px; border-radius: 10px;
}
.line.blue { border-left-color: var(--color-brand-secondary); }
.line.green { border-left-color: var(--color-success); }
.line.amber { border-left-color: var(--color-warning); }
.line.red { border-left-color: var(--color-error); }
.line p { margin: 6px 0 0; color: var(--color-text-secondary); font-size: 13px; line-height: 1.5; }
.note { font-size: 12px; color: var(--color-text-secondary); margin-top: 4px; }
.legend { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
.mini {
  padding: 10px; border: 1px solid var(--color-border-default);
  border-radius: 12px; background: var(--color-bg-subtle); font-size: 13px;
}
.kpi { font-size: 34px; font-weight: 900; color: var(--color-brand-secondary); line-height: 1; }
.foot { margin-top: 8px; font-size: 12px; color: var(--color-text-secondary); }
.notice {
  background: #fffbeb; border-left: 4px solid #f6c84c; padding: 12px 14px;
  margin: 12px 0; border-radius: 8px; font-size: 14px; line-height: 1.55;
}
.notice code { background: rgba(0,0,0,0.06); padding: 2px 6px; border-radius: 4px; font-size: 13px; }
.muted { color: #666; font-size: 13px; line-height: 1.55; }
.toast {
  position: fixed; left: 50%; bottom: 24px; transform: translateX(-50%) translateY(20px);
  background: #111827; color: #fff; padding: 11px 14px; border-radius: 999px;
  opacity: 0; pointer-events: none; z-index: 10000; transition: .18s ease;
}
.toast.show { opacity: 1; transform: translateX(-50%) translateY(0); }
.cm-chat-fab {
  position: fixed; right: 24px; bottom: 24px; width: 60px; height: 60px; border-radius: 50%;
  border: none; background: linear-gradient(135deg, #6366f1, #a855f7); color: #fff;
  display: flex; align-items: center; justify-content: center; box-shadow: 0 18px 40px rgba(79,70,229,.55);
  cursor: pointer; z-index: 9999; transition: transform .18s ease, box-shadow .18s ease;
}
.cm-chat-fab:hover { transform: translateY(-2px) scale(1.02); box-shadow: 0 22px 50px rgba(79,70,229,.72); }
.cm-chat-fab svg { width: 26px; height: 26px; }
.cm-chat-widget {
  position: fixed; right: 24px; bottom: 96px; width: 360px; max-width: calc(100vw - 32px);
  background: #fff; border-radius: 24px; box-shadow: var(--shadow-lg); font-family: var(--chat-font);
  display: flex; flex-direction: column; overflow: hidden; opacity: 0; transform: translateY(12px) scale(.97);
  pointer-events: none; z-index: 9999; transition: opacity .2s ease, transform .2s ease;
}
.cm-chat-widget.cm-open { opacity: 1; transform: translateY(0) scale(1); pointer-events: auto; }
.cm-chat-header {
  padding: 14px 16px 12px; background: radial-gradient(circle at top left, #6366f1, #1e293b 45%, #020617 100%);
  color: #e5e7eb; display: flex; align-items: center; gap: 10px;
}
.cm-chat-avatar {
  width: 40px; height: 40px; border-radius: 999px; border: 2px solid rgba(248,250,252,.8);
  background: linear-gradient(145deg, #eef2ff, #a855f7); display: flex; align-items: center; justify-content: center;
  color: #111827; font-weight: 800; font-size: 18px;
}
.cm-chat-header-main { flex: 1; }
.cm-chat-title { font-size: 15px; font-weight: 700; color: #f9fafb; }
.cm-chat-subtitle { font-size: 12px; color: #cbd5f5; display: flex; align-items: center; gap: 6px; }
.cm-chat-status-dot { width: 8px; height: 8px; border-radius: 50%; background: #22c55e; box-shadow: 0 0 0 3px rgba(34,197,94,.25); }
.cm-chat-close { border: none; background: transparent; color: #e5e7eb; cursor: pointer; padding: 4px; border-radius: 999px; }
.cm-chat-body { background: #f9fafb; padding: 10px 12px 12px; max-height: 380px; overflow-y: auto; }
.cm-chat-system { font-size: 11px; color: #6b7280; text-align: center; margin: 4px 0 10px; }
.cm-chat-bubbles { display: flex; flex-direction: column; gap: 8px; }
.cm-msg-row { display: flex; gap: 6px; }
.cm-msg-row.agent { justify-content: flex-start; }
.cm-msg-row.user { justify-content: flex-end; }
.cm-msg-bubble { max-width: 82%; padding: 8px 11px; border-radius: 16px; font-size: 13px; line-height: 1.4; position: relative; }
.cm-msg-bubble.agent { background: #fff; color: #0f172a; border-bottom-left-radius: 4px; box-shadow: 0 10px 20px rgba(15,23,42,.08); }
.cm-msg-bubble.user { background: linear-gradient(135deg, #4f46e5, #6366f1); color: #eef2ff; border-bottom-right-radius: 4px; box-shadow: 0 10px 24px rgba(79,70,229,.5); }
.cm-msg-meta { font-size: 10px; color: #9ca3af; margin-top: 2px; }
.cm-msg-meta.user { text-align: right; }
.cm-typing { display: flex; align-items: center; gap: 6px; padding: 4px 2px; font-size: 11px; color: #6b7280; }
.cm-typing-dots span {
  display: inline-block; width: 4px; height: 4px; margin-right: 2px; border-radius: 50%; background: #9ca3af;
  animation: cm-bounce 1s infinite ease-in-out;
}
.cm-typing-dots span:nth-child(2) { animation-delay: .12s; }
.cm-typing-dots span:nth-child(3) { animation-delay: .24s; }
@keyframes cm-bounce {
  0%, 80%, 100% { transform: translateY(0); opacity: .4; }
  40% { transform: translateY(-3px); opacity: 1; }
}
.cm-chat-footer { border-top: 1px solid #e5e7eb; background: #fff; padding: 6px 8px 8px; display: flex; flex-direction: column; gap: 4px; }
.cm-chat-input-row { display: flex; align-items: flex-end; gap: 6px; }
.cm-chat-input-wrapper { flex: 1; background: #f3f4f6; border-radius: 999px; padding: 6px 12px; display: flex; align-items: flex-end; gap: 6px; }
.cm-chat-textarea { flex: 1; border: none; background: transparent; resize: none; max-height: 72px; min-height: 20px; outline: none; font-size: 13px; font-family: var(--chat-font); }
.cm-chat-emoji-btn { border: none; background: transparent; cursor: pointer; font-size: 17px; opacity: .8; padding: 0 2px 2px 0; }
.cm-chat-send-btn {
  width: 34px; height: 34px; border-radius: 999px; border: none; background: linear-gradient(135deg, #4f46e5, #22c55e);
  color: #fff; display: flex; align-items: center; justify-content: center; cursor: pointer; box-shadow: 0 10px 25px rgba(34,197,94,.45);
}
.cm-chat-send-btn:disabled { opacity: .5; box-shadow: none; cursor: default; }
.cm-chat-footer-hint { font-size: 10px; color: #9ca3af; text-align: right; padding: 0 4px; }
@media (max-width: 840px) {
  .grid { grid-template-columns: 1fr; }
  .actions, .legend { grid-template-columns: 1fr; }
  .title { font-size: var(--text-h3); }
  .source-row { grid-template-columns: 1fr; }
}
@media (max-width: 480px) {
  .hero { grid-template-columns: 1fr; }
  .cm-chat-widget { right: 12px; left: 12px; width: auto; bottom: 84px; }
  .cm-chat-fab { right: 16px; bottom: 16px; }
}
</style>
</head>
<body>
<div class="wrap">
  <div class="hero">
    <div class="icon">⚡</div>
    <div>
      <div class="title">Tool Trộn - Làm Sạch & Xuất Dữ Liệu</div>
      <div class="sub">Bản Go chạy thật: hút dữ liệu mẫu, quét, gắn nhãn, trộn, chia đoạn và xuất ghi chú.</div>
      <div class="status-pill"><span class="dot"></span><span>Server Go đang sẵn sàng tại localhost:8080</span></div>
    </div>
  </div>

  <div class="grid">
    <div class="stack">
      <div class="card">
        <h3>1) Nguồn dữ liệu</h3>
        <label class="label" for="sourceInput">Link Git / thư mục / file</label>
        <div class="source-row">
          <input id="sourceInput" class="text-input" value="du-lieu-demo.txt" placeholder="Dán link hoặc nhập tên nguồn dữ liệu">
          <button class="btn primary" data-action="load">Hút dữ liệu</button>
        </div>
        <div class="tagbar">
          <span class="tag">TXT</span><span class="tag">DOCX</span><span class="tag">PDF</span><span class="tag">MD</span><span class="tag">CSV</span><span class="tag err">Bỏ dòng trùng</span>
        </div>
      </div>

      <div class="card">
        <h3>2) Nội dung đầu vào</h3>
        <textarea id="rawText" class="textarea" placeholder="Dán văn bản cần làm sạch vào đây, hoặc bấm Hút dữ liệu để nạp mẫu."></textarea>
        <div class="actions">
          <button class="btn success" data-action="clean">🔍 Quét & làm sạch</button>
          <button class="btn warn" data-action="mix">🔄 Trộn có cấu trúc</button>
          <button class="btn info" data-action="split">✂️ Tự chia đoạn</button>
          <button class="btn primary" data-action="export">📤 Xuất bản ghi chú</button>
        </div>
        <div class="notice" id="message">Bấm <strong>Hút dữ liệu</strong> để nạp mẫu, hoặc dán dữ liệu thật rồi bấm <strong>Quét & làm sạch</strong>.</div>
      </div>

      <div class="card">
        <h3>3) Xem trước văn bản đã phân đoạn</h3>
        <div class="preview" id="preview">
          <div class="line blue">
            <strong>[MỞ ĐẦU - Tháng 3]</strong>
            <div class="note">Nguồn: báo_cao_t3.docx • Ghi chú: đoạn giới thiệu, giữ nguyên</div>
          </div>
          <div class="line green">
            <strong>[SỐ LIỆU - Tháng 4]</strong>
            <div class="note">Nguồn: bao_cao_t4.pdf • Ghi chú: có số liệu KPI, ưu tiên đặt sau mở đầu</div>
          </div>
          <div class="line amber">
            <strong>[Ý KIẾN TEAM A]</strong>
            <div class="note">Nguồn: teamA_note.txt • Ghi chú: nội dung bổ sung, nên cho vào phụ lục nếu trùng ý</div>
          </div>
          <div class="line red">
            <strong>[CẢNH BÁO]</strong>
            <div class="note">Mất tiêu đề / lệch dòng / nghi bị trộn sai thứ tự</div>
          </div>
        </div>
      </div>
    </div>

    <div class="stack">
      <div class="card">
        <h3>🎨 Chú giải màu</h3>
        <div class="legend">
          <div class="mini"><strong style="color:var(--color-brand-secondary)">Xanh dương</strong><br>mở đầu / tiêu đề / cấu trúc chính</div>
          <div class="mini"><strong style="color:var(--color-success)">Xanh lá</strong><br>đoạn sạch, nhận diện tốt</div>
          <div class="mini"><strong style="color:var(--color-warning)">Vàng</strong><br>đoạn cần xem lại / có thể trùng</div>
          <div class="mini"><strong style="color:var(--color-error)">Đỏ</strong><br>lỗi chính tả, lệch dòng, mất tiêu đề</div>
        </div>
      </div>

      <div class="card">
        <h3>📊 Nhận diện nhanh</h3>
        <div class="kpi" id="kpiSegments">4 đoạn</div>
        <div class="foot" id="kpiFoot">0 dòng trùng • 2 đoạn cần xem lại • 4 nhãn màu</div>
      </div>

      <div class="card">
        <h3>💡 Ghi chú thông minh</h3>
        <ul style="margin:0;padding-left:18px;line-height:1.7;font-size:14px">
          <li>Mỗi đoạn có nguồn gốc file</li>
          <li>Tự đánh số phần 1.1 / 1.2 / 2.1 khi trộn</li>
          <li>Phát hiện dòng trùng cốt lõi</li>
          <li>Đề xuất vị trí chèn lại tiêu đề</li>
        </ul>
      </div>

      <div class="card">
        <h3>🧰 Cách chạy</h3>
        <p class="muted">Mở terminal trong thư mục chứa file rồi chạy:</p>
        <div class="notice"><code>go run app.go</code><br>Sau đó mở <code>http://localhost:8080</code>.</div>
      </div>
    </div>
  </div>
</div>

<button class="cm-chat-fab" id="cmChatFab" aria-label="Open chat" title="Chat cùng chúng tôi">
  <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
    <path d="M7 11H17" stroke="white" stroke-width="1.8" stroke-linecap="round"></path>
    <path d="M7 7H14" stroke="white" stroke-width="1.8" stroke-linecap="round"></path>
    <path d="M7 15H12" stroke="white" stroke-width="1.8" stroke-linecap="round"></path>
    <path d="M18 4H6C4.89543 4 4 4.89543 4 6V16.5C4 17.6046 4.89543 18.5 6 18.5H8.5L11.5858 21.5858C11.9609 21.9609 12.5 21.6967 12.5 21.1716V18.5H18C19.1046 18.5 20 17.6046 20 16.5V6C20 4.89543 19.1046 4 18 4Z" stroke="white" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"></path>
  </svg>
</button>

<div class="cm-chat-widget" id="cmChatWidget" aria-hidden="true">
  <div class="cm-chat-header">
    <div class="cm-chat-avatar">C</div>
    <div class="cm-chat-header-main">
      <div class="cm-chat-title">Hỗ trợ Công Minh</div>
      <div class="cm-chat-subtitle"><span class="cm-chat-status-dot"></span><span>Online - phản hồi trong vài phút</span></div>
    </div>
    <button class="cm-chat-close" id="cmChatClose" aria-label="Đóng chat">✕</button>
  </div>
  <div class="cm-chat-body" id="cmChatBody">
    <div class="cm-chat-system">Bạn đang chat với đội ngũ hỗ trợ trực tuyến.</div>
    <div class="cm-chat-bubbles" id="cmChatBubbles">
      <div class="cm-msg-row agent">
        <div>
          <div class="cm-msg-bubble agent">Chào bạn! 👋 Mình có thể giúp gì cho bạn hôm nay?</div>
          <div class="cm-msg-meta">Bot hỗ trợ • vài giây trước</div>
        </div>
      </div>
    </div>
    <div class="cm-typing" id="cmTyping" style="display:none;">
      <span>Đang trả lời</span>
      <div class="cm-typing-dots"><span></span><span></span><span></span></div>
    </div>
  </div>
  <div class="cm-chat-footer">
    <div class="cm-chat-input-row">
      <div class="cm-chat-input-wrapper">
        <textarea id="cmChatInput" class="cm-chat-textarea" rows="1" placeholder="Nhập tin nhắn..."></textarea>
        <button class="cm-chat-emoji-btn" type="button" title=":)">😊</button>
      </div>
      <button class="cm-chat-send-btn" id="cmChatSend" type="button" disabled>➤</button>
    </div>
    <div class="cm-chat-footer-hint">Nhấn Enter để gửi • Shift + Enter để xuống dòng</div>
  </div>
</div>

<div class="toast" id="toast"></div>

<script>
(function () {
  const rawText = document.getElementById('rawText');
  const sourceInput = document.getElementById('sourceInput');
  const preview = document.getElementById('preview');
  const message = document.getElementById('message');
  const kpiSegments = document.getElementById('kpiSegments');
  const kpiFoot = document.getElementById('kpiFoot');
  const toast = document.getElementById('toast');
  let lastExportText = '';

  async function runAction(action) {
    setBusy(true);
    try {
      const response = await fetch('/api/process', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ action: action, text: rawText.value, source: sourceInput.value })
      });
      if (!response.ok) throw new Error(await response.text());
      const data = await response.json();
      rawText.value = data.cleanText || rawText.value;
      lastExportText = data.exportText || '';
      render(data);
      if (action === 'export') downloadExport(lastExportText);
      showToast(data.message || 'Đã xử lý xong');
    } catch (error) {
      showToast('Lỗi: ' + error.message);
    } finally {
      setBusy(false);
    }
  }

  function render(data) {
    message.innerHTML = '<strong>✅ ' + escapeHtml(data.message) + '</strong>';
    preview.innerHTML = '';
    (data.segments || []).forEach(function (seg) {
      const item = document.createElement('div');
      item.className = 'line ' + seg.color;
      item.innerHTML =
        '<strong>[' + escapeHtml(seg.label) + '] ' + escapeHtml(seg.title) + '</strong>' +
        '<div class="note">Nguồn: ' + escapeHtml(seg.source) + ' • Ghi chú: ' + escapeHtml(seg.note) + '</div>' +
        '<p>' + escapeHtml(seg.text).replace(/\n/g, '<br>') + '</p>';
      preview.appendChild(item);
    });
    const stats = data.stats || {};
    kpiSegments.textContent = (stats.segments || 0) + ' đoạn';
    kpiFoot.textContent = (stats.duplicates || 0) + ' dòng trùng • ' + (stats.needsReview || 0) + ' đoạn cần xem lại • ' + (stats.cleanLines || 0) + ' dòng sạch';
  }

  function downloadExport(text) {
    if (!text) return;
    const blob = new Blob([text], { type: 'text/plain;charset=utf-8' });
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = 'ban-ghi-chu-da-lam-sach.txt';
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
  }

  function setBusy(isBusy) {
    document.querySelectorAll('[data-action]').forEach(function (button) {
      button.disabled = isBusy;
    });
  }

  function showToast(text) {
    toast.textContent = text;
    toast.classList.add('show');
    clearTimeout(showToast.timer);
    showToast.timer = setTimeout(function () { toast.classList.remove('show'); }, 2600);
  }

  function escapeHtml(value) {
    return String(value || '')
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#039;');
  }

  document.querySelectorAll('[data-action]').forEach(function (button) {
    button.addEventListener('click', function () {
      runAction(button.getAttribute('data-action'));
    });
  });

  runAction('load');
})();

(function () {
  const fab = document.getElementById('cmChatFab');
  const widget = document.getElementById('cmChatWidget');
  const closeBtn = document.getElementById('cmChatClose');
  const body = document.getElementById('cmChatBody');
  const bubbles = document.getElementById('cmChatBubbles');
  const typing = document.getElementById('cmTyping');
  const input = document.getElementById('cmChatInput');
  const sendBtn = document.getElementById('cmChatSend');

  function openChat() {
    widget.classList.add('cm-open');
    widget.setAttribute('aria-hidden', 'false');
    setTimeout(function () { input.focus(); }, 200);
  }

  function closeChat() {
    widget.classList.remove('cm-open');
    widget.setAttribute('aria-hidden', 'true');
  }

  function appendMessage(role, text) {
    const row = document.createElement('div');
    row.className = 'cm-msg-row ' + role;
    const inner = document.createElement('div');
    const bubble = document.createElement('div');
    bubble.className = 'cm-msg-bubble ' + role;
    bubble.innerHTML = escapeHtml(text).replace(/\n/g, '<br>');
    const meta = document.createElement('div');
    meta.className = 'cm-msg-meta' + (role === 'user' ? ' user' : '');
    meta.textContent = role === 'user' ? 'Bạn • vừa xong' : 'Bot hỗ trợ • vừa xong';
    inner.appendChild(bubble);
    inner.appendChild(meta);
    row.appendChild(inner);
    bubbles.appendChild(row);
    body.scrollTop = body.scrollHeight;
  }

  function fakeBotReply(userText) {
    typing.style.display = 'flex';
    body.scrollTop = body.scrollHeight;
    const lower = userText.toLowerCase();
    let reply = 'Cảm ơn bạn đã nhắn! Mình đã nhận được yêu cầu và sẽ phản hồi chi tiết trong thời gian sớm nhất.';
    if (lower.includes('giá') || lower.includes('bao nhiêu')) {
      reply = 'Về giá, bạn cho mình biết thêm nhu cầu cụ thể để mình báo giá chính xác nhất nhé.';
    } else if (lower.includes('lỗi') || lower.includes('bug')) {
      reply = 'Bạn mô tả giúp mình lỗi đang gặp, kèm bước thao tác hoặc hình ảnh nếu có, mình sẽ kiểm tra ngay.';
    } else if (lower.includes('demo') || lower.includes('thử')) {
      reply = 'Mình có thể sắp xếp một buổi demo nhanh. Bạn gửi giúp mình khung giờ phù hợp nhé.';
    }
    setTimeout(function () {
      typing.style.display = 'none';
      appendMessage('agent', reply);
    }, 900 + Math.min(userText.length * 20, 2000));
  }

  function handleSend() {
    const value = input.value.trim();
    if (!value) return;
    appendMessage('user', value);
    input.value = '';
    autoResize();
    sendBtn.disabled = true;
    fakeBotReply(value);
  }

  function autoResize() {
    input.style.height = 'auto';
    input.style.height = Math.min(input.scrollHeight, 72) + 'px';
  }

  function escapeHtml(value) {
    return String(value || '')
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#039;');
  }

  fab.addEventListener('click', openChat);
  closeBtn.addEventListener('click', closeChat);
  sendBtn.addEventListener('click', handleSend);
  input.addEventListener('input', function () {
    sendBtn.disabled = !input.value.trim();
    autoResize();
  });
  input.addEventListener('keydown', function (e) {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      if (!sendBtn.disabled) handleSend();
    }
  });
})();
</script>
</body>
</html>`
