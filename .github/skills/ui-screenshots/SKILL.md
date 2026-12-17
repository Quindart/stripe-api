---
name: ui-screenshots
description: 'Chụp ảnh màn hình ứng dụng web trong quá trình phát triển bằng Playwright.'
---

# UI Screenshots

Dùng skill này để chụp trang web đang chạy, các trạng thái tương tác và ảnh trước/sau bằng Playwright Node.js.

## Điều kiện tiên quyết

Chạy từ `threadly-webapp-v1/threadly-web-v1/`:

```bash
pnpm exec playwright install chromium
```

## Chụp ảnh toàn trang

```javascript
import { chromium } from "@playwright/test";

const browser = await chromium.launch();
const page = await browser.newPage({
  viewport: { width: 1400, height: 5000 },
  deviceScaleFactor: 1,
});
await page.goto("http://127.0.0.1:3100", { waitUntil: "networkidle" });
await page.waitForTimeout(4000);
await page.screenshot({ path: "screenshot-raw.png", fullPage: true });
await browser.close();
```

- Chụp một ảnh raw rồi cắt bằng công cụ xử lý ảnh nếu cần.
- Dùng cùng viewport và vùng cắt cho cặp ảnh trước/sau.
- Với trạng thái tương tác, chụp cả trạng thái trước và sau khi thao tác.
- Nếu thay đổi chưa commit, dùng `git stash push -m before-shot -- <files>` để tạm cất trước khi chụp, rồi `git stash pop` để khôi phục. Không dùng `git checkout <ref> -- <files>` vì có thể ghi đè thay đổi chưa commit.

## Trạng thái tương tác

```javascript
await page.getByRole("button", { name: "Open menu" }).hover();
await page.screenshot({ path: "screenshot-hover.png", fullPage: true });
```

Di chuột ra vùng trống sau khi click nếu cần chụp trạng thái đã chọn mà không có hiệu ứng hover.

## Hạn chế

- Website phải chạy cục bộ hoặc có URL truy cập được.
- Một số ứng dụng render phía client cần thời gian chờ riêng sau `networkidle`.
