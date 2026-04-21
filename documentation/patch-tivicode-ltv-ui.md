# Patch: Nghiên cứu ×2, Lò ×3, Ký ức 2 thanh %

Plan mode chặn sửa `.js`/`.html` tự động — copy thủ công hoặc chạy Agent.

## A. `services/orchestrator/src/longTermMemory.js`

Thay toàn bộ hàm `longTermStats` bằng:

```js
export async function longTermStats() {
  const path = "services/orchestrator/data/longterm-memory.jsonl";
  const quotaLinesDay = Math.max(1, Number(process.env.LTV_QUOTA_LINES_DAY || 30));
  const quotaBytesTotal = Math.max(1024, Number(process.env.LTV_QUOTA_BYTES_TOTAL || 5 * 1024 * 1024));
  try {
    const s = await stat(LONGTERM_FILE);
    const raw = await readFile(LONGTERM_FILE, "utf8");
    const lines = raw.split("\n").filter((l) => l.trim());
    const d = new Date();
    const startUtcDay = Date.UTC(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate());
    let linesToday = 0;
    for (const line of lines) {
      try {
        const o = JSON.parse(line);
        if (Number(o.ts) >= startUtcDay) linesToday++;
      } catch {
        /* skip */
      }
    }
    const pctDay = Math.min(100, Math.round((linesToday / quotaLinesDay) * 1000) / 10);
    const pctTotal = Math.min(100, Math.round((s.size / quotaBytesTotal) * 1000) / 10);
    return {
      bytes: s.size,
      lines: lines.length,
      linesToday,
      path,
      quotaLinesDay,
      quotaBytesTotal,
      pctDay,
      pctTotal
    };
  } catch {
    return {
      bytes: 0,
      lines: 0,
      linesToday: 0,
      path,
      quotaLinesDay,
      quotaBytesTotal,
      pctDay: 0,
      pctTotal: 0
    };
  }
}
```

**Env (tuỳ chọn):** `LTV_QUOTA_LINES_DAY` (mặc định 30), `LTV_QUOTA_BYTES_TOTAL` (mặc định 5MB).

## B. `apps/ui/public/tivicode-subapp.html`

### B1. Trong `<style>`, trước `</style>`, thêm:

```css
        #col1-layer2 { zoom: 2; }
        #col1-layer5 { zoom: 5; }
        .ltv-quota-row {
            font-size: 10px;
            font-weight: 800;
            color: #fcd34d;
        }
        .ltv-quota-track {
            height: 8px;
            background: #1e293b;
            border: 1px solid #334155;
            border-radius: 4px;
            overflow: hidden;
        }
        .ltv-quota-fill--day {
            height: 100%;
            background: linear-gradient(90deg, #d97706, #fbbf24);
            transition: width 0.35s ease;
        }
        .ltv-quota-fill--total {
            height: 100%;
            background: linear-gradient(90deg, #0e7490, #22d3ee);
            transition: width 0.35s ease;
        }
        @supports not (zoom: 1) {
            #col1-layer2 { zoom: unset; font-size: 22px; }
            #col1-layer5 { zoom: unset; font-size: 44px; }
        }
```

### B2. Sau `<div id="ltv-stats" ...></div>`, chèn khối thanh %:

```html
                        <div class="space-y-2 shrink-0" id="ltv-quota-wrap">
                            <div>
                                <div class="ltv-quota-row flex justify-between items-baseline gap-2">
                                    <span>Sử dụng trong ngày (dòng / hạn mức)</span>
                                    <span id="ltv-pct-day-label" class="text-amber-300 font-mono">0%</span>
                                </div>
                                <div class="ltv-quota-track mt-0.5">
                                    <div id="ltv-pct-day-fill" class="ltv-quota-fill--day" style="width:0%"></div>
                                </div>
                            </div>
                            <div>
                                <div class="ltv-quota-row flex justify-between items-baseline gap-2 text-cyan-200">
                                    <span>Tổng dung lượng file (so hạn mức)</span>
                                    <span id="ltv-pct-total-label" class="text-cyan-300 font-mono">0%</span>
                                </div>
                                <div class="ltv-quota-track mt-0.5">
                                    <div id="ltv-pct-total-fill" class="ltv-quota-fill--total" style="width:0%"></div>
                                </div>
                            </div>
                        </div>
```

### B3. Trong `refreshLongTermTivi`, thay khối `try` sau khi `orchLongtermFetchJson("/api/longterm-memory/stats")` bằng logic cập nhật `statsEl` + `ltv-pct-*` như sau:

```js
                const st = await orchLongtermFetchJson("/api/longterm-memory/stats");
                const qd = st.quotaLinesDay ?? 30;
                const qb = st.quotaBytesTotal ?? 5242880;
                const lt = st.linesToday ?? 0;
                const pctD = typeof st.pctDay === "number" ? st.pctDay : 0;
                const pctT = typeof st.pctTotal === "number" ? st.pctTotal : 0;
                statsEl.textContent = `Hiện tại: ${st.lines} dòng (${lt} hôm nay) · ${(st.bytes / 1024).toFixed(1)} KB — hạn: ${qd} dòng/ngày · ${(qb / 1024).toFixed(0)} KB tổng`;
                const dayFill = document.getElementById("ltv-pct-day-fill");
                const dayLbl = document.getElementById("ltv-pct-day-label");
                const totFill = document.getElementById("ltv-pct-total-fill");
                const totLbl = document.getElementById("ltv-pct-total-label");
                if (dayFill) dayFill.style.width = `${Math.min(100, pctD)}%`;
                if (dayLbl) dayLbl.textContent = `${pctD}% (${lt}/${qd})`;
                if (totFill) totFill.style.width = `${Math.min(100, pctT)}%`;
                if (totLbl)
                    totLbl.textContent = `${pctT}% (${(st.bytes / 1024).toFixed(1)} / ${(qb / 1024).toFixed(0)} KB)`;
                const data = await orchLongtermFetchJson("/api/longterm-memory/list?limit=120");
                renderLtvItems(listEl, data.items || []);
```

Trong `catch` của cùng hàm, reset 4 phần tử `ltv-pct-*` về 0 / `—`.

## Chạy được

Sau khi sửa orchestrator: `npm run dev` (hoặc restart service). Mở TiviCode, tab **KÝ ỨC** → **Làm mới** để thấy thanh % (cần API `/api/longterm-memory/stats` trả field mới).
