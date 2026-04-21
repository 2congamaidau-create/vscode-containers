# Tab LÒ (mục 5) — full diện tích, chữ lớn, tín hiệu lên/xuống, % sinh tồn

Plan mode có thể chặn sửa `.html` tự động — dán thủ công vào [`tivicode-subapp.html`](../ai-fortress/apps/ui/public/tivicode-subapp.html) hoặc bật **Agent mode**.

## 1. CSS — thêm trước `</style>` (sau block `body[data-mha-theme="red"]`)

```css
        /* Tab LÒ: full layer, chữ lớn — không zoom */
        #col1-layer5.layer {
            padding: 6px;
            gap: 0;
        }
        #col1-layer5 .kaggle-lo-full {
            flex: 1 1 0;
            min-height: 0;
            display: flex;
            flex-direction: column;
            gap: 10px;
            padding: 12px 14px;
            font-size: 15px;
            font-weight: 700;
            line-height: 1.35;
        }
        #col1-layer5 .kaggle-lo-full .kaggle-lo-title {
            font-size: 16px;
            font-weight: 900;
            letter-spacing: 0.06em;
        }
        #col1-layer5 .kaggle-lo-full input,
        #col1-layer5 .kaggle-lo-full button {
            font-size: 14px !important;
            font-weight: 800 !important;
            padding: 10px 12px !important;
            min-height: 40px;
        }
        #col1-layer5 .kaggle-lo-full code { font-size: 13px; }
        #col1-layer5 .kaggle-signal-box {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 8px;
            flex-shrink: 0;
        }
        #col1-layer5 .kaggle-signal-cell {
            background: rgba(0, 0, 0, 0.55);
            border: 1px solid rgba(234, 88, 12, 0.45);
            border-radius: 8px;
            padding: 10px;
        }
        #col1-layer5 .kaggle-signal-cell h4 {
            margin: 0 0 6px 0;
            font-size: 12px;
            font-weight: 900;
            text-transform: uppercase;
            color: #fb923c;
        }
        #col1-layer5 .kaggle-signal-cell p {
            margin: 0;
            font-size: 13px;
            font-weight: 600;
            color: #e2e8f0;
            word-break: break-word;
        }
        #col1-layer5 .kaggle-survival-wrap { flex-shrink: 0; }
        #col1-layer5 .kaggle-survival-label {
            display: flex;
            justify-content: space-between;
            align-items: baseline;
            font-size: 13px;
            font-weight: 900;
            color: #a7f3d0;
            margin-bottom: 4px;
        }
        #col1-layer5 .kaggle-survival-track {
            height: 14px;
            background: #1e293b;
            border: 1px solid #334155;
            border-radius: 6px;
            overflow: hidden;
        }
        #col1-layer5 .kaggle-survival-fill {
            height: 100%;
            width: 0%;
            background: linear-gradient(90deg, #059669, #34d399);
            transition: width 0.4s ease;
        }
        #col1-layer5 .kaggle-lo-scroll {
            flex: 1 1 0;
            min-height: 0;
            overflow-y: auto;
            display: flex;
            flex-direction: column;
            gap: 10px;
            padding-right: 4px;
        }
```

## 2. HTML — thay toàn bộ khối `<div id="col1-layer5" ...> ... </div>`

```html
                <div id="col1-layer5" class="layer flex flex-col min-h-0">
                    <div class="kaggle-lo-full bg-[#0a0805] border-2 border-orange-700/70 rounded-lg shadow-inner">
                        <span class="kaggle-lo-title text-orange-400 uppercase border-b border-orange-900/50 pb-2 shrink-0"><i class="fas fa-fire mr-2"></i>Lò Kaggle — full màn</span>
                        <div class="kaggle-survival-wrap">
                            <div class="kaggle-survival-label">
                                <span>Sinh tồn an toàn (ước lượng pipeline)</span>
                                <span id="kaggle-survival-pct" class="text-emerald-300 font-mono">—%</span>
                            </div>
                            <div class="kaggle-survival-track">
                                <div id="kaggle-survival-fill" class="kaggle-survival-fill"></div>
                            </div>
                        </div>
                        <div class="kaggle-signal-box">
                            <div class="kaggle-signal-cell">
                                <h4><i class="fas fa-arrow-up"></i> Tín hiệu bắn lên</h4>
                                <p id="kaggle-signal-up">Chưa có lệnh push.</p>
                            </div>
                            <div class="kaggle-signal-cell">
                                <h4><i class="fas fa-arrow-down"></i> Tín hiệu thu về</h4>
                                <p id="kaggle-signal-down">Chưa có status / thu hoạch.</p>
                            </div>
                        </div>
                        <p class="text-gray-400 m-0 shrink-0 text-sm font-semibold leading-snug"><code class="text-orange-200/90">ai-fortress/.kaggle/kaggle.json</code> · <code class="text-orange-200/90">KAGGLE_CONFIG_DIR=./.kaggle</code> · CLI <code class="text-orange-200/90">kaggle</code> trên máy :8787.</p>
                        <div class="kaggle-lo-scroll">
                            <input id="kaggle-kernel-slug" type="text" class="w-full bg-black border border-orange-900/60 text-orange-200 rounded font-mono outline-none focus:border-orange-500" placeholder="Slug user/kernel — để trống = kernel-metadata" autocomplete="off"/>
                            <input id="kaggle-dataset-link" type="text" class="w-full bg-black border border-orange-900/50 text-gray-300 rounded outline-none focus:border-orange-500" placeholder="Dataset: link hoặc owner/slug" autocomplete="off"/>
                            <div class="grid grid-cols-2 gap-2">
                                <input id="kaggle-accelerator" type="text" class="bg-black border border-gray-700 text-amber-200/90 rounded font-mono outline-none focus:border-amber-600" placeholder="GPU: NvidiaTeslaT4" title="--accelerator" autocomplete="off"/>
                                <input id="kaggle-timeout-sec" type="number" min="0" class="bg-black border border-gray-700 text-gray-300 rounded font-mono outline-none focus:border-amber-600" placeholder="Timeout s" title="-t"/>
                            </div>
                            <div class="grid grid-cols-2 gap-2">
                                <button type="button" id="kaggle-push-btn" class="bg-orange-900/70 border border-orange-500 text-orange-50 font-black rounded uppercase">KHAI HỎA</button>
                                <button type="button" id="kaggle-push-alt-btn" class="bg-orange-950/90 border border-orange-700 text-orange-200 font-black rounded uppercase">ĐẨY LÒ</button>
                                <button type="button" id="kaggle-status-btn" class="bg-gray-800 border border-gray-500 text-gray-200 font-black rounded uppercase">KIỂM LÒ</button>
                                <button type="button" id="kaggle-files-btn" class="bg-slate-800 border border-slate-500 text-slate-100 font-black rounded uppercase">FILE OUT</button>
                            </div>
                            <input id="kaggle-harvest-pattern" type="text" class="w-full bg-black border border-emerald-900/50 text-emerald-200/90 rounded font-mono outline-none focus:border-emerald-600" placeholder="Thu hoạch regex (tuỳ chọn) vd .*\\.pt$" autocomplete="off"/>
                            <div class="flex flex-col sm:flex-row gap-2 items-stretch">
                                <button type="button" id="kaggle-harvest-btn" class="flex-1 bg-emerald-900/70 border border-emerald-600 text-emerald-100 font-black rounded uppercase opacity-50 cursor-not-allowed" disabled>THU HOẠCH</button>
                                <span id="kaggle-forge-line" class="text-gray-400 font-mono flex-1 min-w-0 flex items-center text-sm font-bold break-words">Chưa kiểm tra Kaggle.</span>
                            </div>
                        </div>
                    </div>
                </div>
```

## 3. JavaScript — sau `let lastKaggleKernelSlug` (hoặc gần các biến Kaggle)

```js
        let kaggleLastUpSignal = "Chưa có lệnh push.";
        let kaggleLastDownSignal = "Chưa có status / thu hoạch.";
        window._kaggleCredsOk = false;
        window._kaggleOrchOk = true;
        window._kaggleForgeStatus = "";

        function setKaggleSignalUp(text) {
            kaggleLastUpSignal = String(text || "").slice(0, 500);
            const el = document.getElementById("kaggle-signal-up");
            if (el) el.textContent = kaggleLastUpSignal;
            updateKaggleLoDashboard();
        }
        function setKaggleSignalDown(text) {
            kaggleLastDownSignal = String(text || "").slice(0, 500);
            const el = document.getElementById("kaggle-signal-down");
            if (el) el.textContent = kaggleLastDownSignal;
            updateKaggleLoDashboard();
        }
        function updateKaggleLoDashboard() {
            const fill = document.getElementById("kaggle-survival-fill");
            const pctEl = document.getElementById("kaggle-survival-pct");
            let pct = 28;
            if (window._kaggleOrchOk) pct += 18;
            if (window._kaggleCredsOk) pct += 22;
            const st = window._kaggleForgeStatus || "";
            if (st === "CHIN") pct += 22;
            else if (st === "DANG_LUYEN" || st === "DANG_NAU") pct += 12;
            if (st === "LO_HONG") pct -= 35;
            if (st === "OFFLINE") pct -= 15;
            pct = Math.max(8, Math.min(100, Math.round(pct)));
            if (fill) fill.style.width = pct + "%";
            if (pctEl) pctEl.textContent = pct + "%";
        }
```

## 4. Sửa `refreshKaggleUiHint`

Sau khi parse JSON:

```js
                window._kaggleOrchOk = true;
                window._kaggleCredsOk = !!j.credentialsPresent;
                if (!line.dataset.pinned) { ... }
                updateKaggleLoDashboard();
```

Trong `catch`: `window._kaggleOrchOk = false;` rồi `updateKaggleLoDashboard();`

## 5. `kagglePushForge`

- Đầu hàm: `setKaggleSignalUp("Đang bắn push… " + new Date().toLocaleTimeString("vi-VN"));`
- Khi OK: `setKaggleSignalUp("Push OK · " + (j.kernelId || slug || "?") + " · " + new Date().toLocaleTimeString("vi-VN"));`
- Khi lỗi: `setKaggleSignalUp("Push lỗi: " + …);`

## 6. `kaggleCheckForgeStatus`

- Gán `window._kaggleForgeStatus = j.status || "OFFLINE";`
- `setKaggleSignalDown("Lò: " + (j.status || "?") + " · " + (j.slug || slug || "") + " · " + new Date().toLocaleTimeString("vi-VN"));`
- Khi chỉnh `kaggle-forge-line`, **bỏ** class `text-[8px]` — dùng `text-sm text-emerald-400` (v.v.) để khớp chữ lớn.

## 7. `kaggleHarvestForge`

- Khi OK: `setKaggleSignalDown("Thu về OK → " + (j.dest || "") + " · " + new Date().toLocaleTimeString("vi-VN"));`
- Khi lỗi: `setKaggleSignalDown("Thu về lỗi: " + …);`

## 8. `kaggleListKernelFiles`

- Khi OK: `setKaggleSignalDown("Đã liệt kê file output (xem log cố vấn). " + new Date().toLocaleTimeString("vi-VN"));`

---

**Ghi chú:** `% sinh tồn` là **heuristic UI** (credentials + orchestrator + trạng thái lò), không thay thế giám sát thật. `zoom: 5` thường **không** phóng đủ trên một số layout — dùng **font-size + flex full height** như trên.
