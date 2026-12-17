---
name: web-design-reviewer
description: 'Skill này cho phép kiểm tra trực quan các website đang chạy cục bộ hoặc từ xa để phát hiện và sửa các lỗi thiết kế. Được kích hoạt bởi các yêu cầu như "review website design", "check the UI", "fix the layout", "find design problems". Phát hiện các vấn đề về responsive, khả năng truy cập (accessibility), tính nhất quán về hình ảnh và bố cục bị vỡ, sau đó sửa ở mức mã nguồn.'
---

# Web Design Reviewer

Skill này cho phép kiểm tra trực quan và xác minh chất lượng thiết kế website, phát hiện và sửa các vấn đề ở mức mã nguồn.

## Phạm vi áp dụng

- Website tĩnh (HTML/CSS/JS)
- Các framework SPA như React / Vue / Angular / Svelte
- Các framework full-stack như Next.js / Nuxt / SvelteKit
- Các nền tảng CMS như WordPress / Drupal
- Bất kỳ ứng dụng web nào khác

## Điều kiện tiên quyết

### Bắt buộc

1. **Website mục tiêu phải đang chạy**
   - Server phát triển cục bộ (ví dụ: `http://127.0.0.1:3100`)
   - Môi trường staging
   - Môi trường production (chỉ dùng để review chỉ đọc)

2. **Phải có khả năng tự động hóa trình duyệt**
   - Chụp ảnh màn hình
   - Điều hướng trang
   - Lấy thông tin DOM

3. **Truy cập được mã nguồn (khi thực hiện sửa lỗi)**
   - Dự án phải nằm trong workspace

## Tổng quan quy trình

```mermaid
flowchart TD
    A[Step 1: Information Gathering] --> B[Step 2: Visual Inspection]
    B --> C[Step 3: Issue Fixing]
    C --> D[Step 4: Re-verification]
    D --> E{Issues Remaining?}
    E -->|Còn lỗi và chưa quá 3 vòng| B
    E -->|Hết lỗi hoặc đã 3 vòng| F[Completion Report]
```

---

## Bước 1: Giai đoạn thu thập thông tin

### 1.1 Xác nhận URL

Nếu chưa có URL, hãy dùng URL mặc định của workspace này. Chỉ hỏi người dùng nếu URL đó không phản hồi:

> `http://127.0.0.1:3100`

### 1.2 Tìm hiểu cấu trúc dự án

Khi thực hiện sửa lỗi, hãy thu thập các thông tin sau:

| Mục | Câu hỏi ví dụ |
|------|------------------|
| Framework | Bạn đang dùng React / Vue / Next.js, v.v.? |
| Phương pháp viết style | CSS / SCSS / Tailwind / CSS-in-JS, v.v. |
| Vị trí mã nguồn | File style và component nằm ở đâu? |
| Phạm vi review | Chỉ một số trang cụ thể hay toàn bộ site? |

### 1.3 Tự động nhận diện dự án

Thử tự động nhận diện từ các file trong workspace:

```
Detection targets:
├── package.json     → Framework and dependencies
├── tsconfig.json    → TypeScript usage
├── tailwind.config  → Tailwind CSS
├── next.config      → Next.js
├── vite.config      → Vite
├── nuxt.config      → Nuxt
└── src/ or app/     → Source directory
```

### 1.4 Xác định phương pháp viết style

| Phương pháp | Cách nhận diện | Đối tượng cần sửa |
|--------|-----------|-------------|
| CSS thuần | File `*.css` | CSS toàn cục hoặc CSS của component |
| SCSS/Sass | `*.scss`, `*.sass` | File SCSS |
| CSS Modules | `*.module.css` | File CSS module |
| Tailwind CSS | `tailwind.config.*` | className trong component |
| styled-components | `styled.` trong code | File JS/TS |
| Emotion | import `@emotion/` | File JS/TS |
| CSS-in-JS (khác) | Inline style | File JS/TS |

---

## Bước 2: Giai đoạn kiểm tra trực quan

### 2.1 Duyệt qua các trang

1. Điều hướng đến URL được chỉ định
2. Chụp ảnh màn hình
3. Lấy cấu trúc/snapshot DOM (nếu có thể)
4. Nếu còn các trang khác, duyệt qua thanh điều hướng

### 2.2 Các hạng mục kiểm tra

Thực hiện theo [references/visual-checklist.md](references/visual-checklist.md) trong lúc kiểm tra và một lần nữa khi xác minh sau khi sửa.

#### Vấn đề về bố cục

| Vấn đề | Mô tả | Mức độ |
|-------|-------------|----------|
| Phần tử bị tràn (Element Overflow) | Nội dung tràn ra khỏi phần tử cha hoặc viewport | Cao |
| Phần tử chồng lấp (Element Overlap) | Các phần tử chồng lên nhau ngoài ý muốn | Cao |
| Lỗi căn chỉnh | Vấn đề căn chỉnh grid hoặc flex | Trung bình |
| Khoảng cách không nhất quán | Padding/margin không đồng đều | Trung bình |
| Văn bản bị cắt (Text Clipping) | Văn bản dài không được xử lý đúng | Trung bình |

#### Vấn đề về responsive

| Vấn đề | Mô tả | Mức độ |
|-------|-------------|----------|
| Không thân thiện với mobile | Bố cục bị vỡ trên màn hình nhỏ | Cao |
| Lỗi breakpoint | Chuyển đổi không tự nhiên khi kích thước màn hình thay đổi | Trung bình |
| Vùng chạm (Touch Targets) | Nút quá nhỏ trên mobile | Trung bình |

#### Vấn đề về khả năng truy cập (Accessibility)

| Vấn đề | Mô tả | Mức độ |
|-------|-------------|----------|
| Độ tương phản không đủ | Tỷ lệ tương phản giữa văn bản và nền thấp | Cao |
| Không có trạng thái focus | Không xác định được trạng thái khi điều hướng bằng bàn phím | Cao |
| Thiếu văn bản alt | Hình ảnh không có văn bản thay thế | Trung bình |

#### Tính nhất quán về hình ảnh

| Vấn đề | Mô tả | Mức độ |
|-------|-------------|----------|
| Font không nhất quán | Lẫn lộn nhiều họ font | Trung bình |
| Màu sắc không nhất quán | Màu thương hiệu không thống nhất | Trung bình |
| Khoảng cách không nhất quán | Khoảng cách giữa các phần tử tương tự không đồng đều | Thấp |

### 2.3 Kiểm thử viewport (Responsive)

Kiểm thử ở các viewport sau:

| Tên | Độ rộng | Thiết bị đại diện |
|------|-------|----------------------|
| Mobile | 375px | iPhone SE/12 mini |
| Tablet | 768px | iPad |
| Desktop | 1280px | PC thông thường |
| Wide | 1920px | Màn hình lớn |

---

## Bước 3: Giai đoạn sửa lỗi

### 3.1 Sắp xếp thứ tự ưu tiên lỗi

```mermaid
block-beta
    columns 1
    block:priority["Priority Matrix"]
        P1["P1: Fix Immediately\n(Layout issues affecting functionality)"]
        P2["P2: Fix Next\n(Visual issues degrading UX)"]
        P3["P3: Fix If Possible\n(Minor visual inconsistencies)"]
    end
```

- **P1: Sửa ngay** (lỗi bố cục ảnh hưởng đến chức năng)
- **P2: Sửa tiếp theo** (lỗi hình ảnh làm giảm UX)
- **P3: Sửa nếu có thể** (sai lệch hình ảnh nhỏ)

### 3.2 Xác định file mã nguồn

Xác định file mã nguồn từ các phần tử có vấn đề:

1. **Tìm theo selector**
   - Tìm trong codebase theo tên class hoặc ID
   - Tìm các định nghĩa style bằng `grep_search`

2. **Tìm theo component**
   - Xác định component từ văn bản hoặc cấu trúc của phần tử
   - Tìm các file liên quan bằng `semantic_search`

3. **Lọc theo mẫu đường dẫn file**
   ```
   Style files: src/**/*.css, styles/**/*
   Components: src/components/**/*
   Pages: src/pages/**, app/**
   ```

### 3.3 Áp dụng bản sửa

#### Hướng dẫn sửa lỗi theo từng framework

Xem chi tiết tại [references/framework-fixes.md](references/framework-fixes.md).

#### Nguyên tắc sửa lỗi

1. **Thay đổi tối thiểu**: Chỉ thực hiện những thay đổi tối thiểu cần thiết để giải quyết vấn đề
2. **Tôn trọng các mẫu có sẵn**: Tuân theo phong cách code hiện có của dự án
3. **Tránh thay đổi gây lỗi**: Cẩn thận để không ảnh hưởng đến các khu vực khác
4. **Thêm comment**: Thêm comment giải thích lý do sửa ở những chỗ phù hợp

---

## Bước 4: Giai đoạn xác minh lại

### 4.1 Xác nhận sau khi sửa

1. Tải lại trình duyệt (hoặc chờ HMR của server phát triển)
2. Chụp ảnh màn hình các khu vực đã sửa
3. So sánh trước và sau

### 4.2 Kiểm thử hồi quy

- Xác minh rằng các bản sửa không ảnh hưởng đến khu vực khác
- Xác nhận hiển thị responsive không bị hỏng

### 4.3 Quyết định lặp lại

```mermaid
flowchart TD
    A{Issues Remaining?}
    A -->|Yes| B[Return to Step 2]
    A -->|No| C[Proceed to Completion Report]
```

**Giới hạn lặp**: Nếu cần sửa hơn 3 lần cho một vấn đề cụ thể, hãy tham khảo ý kiến người dùng

---

## Định dạng đầu ra

### Báo cáo kết quả review

```markdown
# Web Design Review Results

## Summary

| Item | Value |
|------|-------|
| Target URL | {URL} |
| Framework | {Detected framework} |
| Styling | {CSS / Tailwind / etc.} |
| Tested Viewports | Desktop, Mobile |
| Issues Detected | {N} |
| Issues Fixed | {M} |

## Detected Issues

### [P1] {Issue Title}

- **Page**: {Page path}
- **Element**: {Selector or description}
- **Issue**: {Detailed description of the issue}
- **Fixed File**: `{File path}`
- **Fix Details**: {Description of changes}
- **Screenshot**: Before/After

### [P2] {Issue Title}
...

## Unfixed Issues (if any)

### {Issue Title}
- **Reason**: {Why it was not fixed/could not be fixed}
- **Recommended Action**: {Recommendations for user}

## Recommendations

- {Suggestions for future improvements}
```

---

## Năng lực yêu cầu

| Năng lực | Mô tả | Bắt buộc |
|------------|-------------|----------|
| Điều hướng trang web | Truy cập URL, chuyển trang | ✅ |
| Chụp ảnh màn hình | Chụp hình ảnh trang | ✅ |
| Phân tích hình ảnh | Phát hiện lỗi hình ảnh | ✅ |
| Lấy DOM | Lấy cấu trúc trang | Khuyến nghị |
| Đọc/ghi file | Đọc và chỉnh sửa mã nguồn | Bắt buộc khi sửa lỗi |
| Tìm kiếm code | Tìm kiếm code trong dự án | Bắt buộc khi sửa lỗi |

---

## Triển khai tham khảo

### Triển khai với Playwright MCP

[Playwright MCP](https://github.com/microsoft/playwright-mcp) được khuyến nghị làm triển khai tham khảo cho skill này.

| Năng lực | Công cụ Playwright MCP | Mục đích |
|------------|---------------------|---------|
| Điều hướng | `browser_navigate` | Truy cập URL |
| Snapshot | `browser_snapshot` | Lấy cấu trúc DOM |
| Ảnh màn hình | `browser_take_screenshot` | Hình ảnh phục vụ kiểm tra trực quan |
| Click | `browser_click` | Tương tác với các phần tử tương tác |
| Resize | `browser_resize` | Kiểm thử responsive |
| Console | `browser_console_messages` | Phát hiện lỗi JS |

#### Ví dụ cấu hình (MCP Server)

```json
{
  "mcpServers": {
    "playwright": {
      "command": "npx",
      "args": ["-y", "@playwright/mcp@latest", "--caps=vision"]
    }
  }
}
```

### Các công cụ tự động hóa trình duyệt tương thích khác

| Công cụ | Đặc điểm |
|------|----------|
| Selenium | Hỗ trợ nhiều trình duyệt, nhiều ngôn ngữ |
| Puppeteer | Tập trung vào Chrome/Chromium, Node.js |
| Cypress | Dễ tích hợp với kiểm thử E2E |
| WebDriver BiDi | Giao thức thế hệ mới được chuẩn hóa |

Có thể triển khai cùng quy trình này với các công cụ trên. Miễn là chúng cung cấp các năng lực cần thiết (điều hướng, chụp ảnh màn hình, lấy DOM), việc chọn công cụ là linh hoạt.

---

## Thực hành tốt nhất

### NÊN làm (Khuyến nghị)

- ✅ Luôn lưu ảnh màn hình trước khi sửa
- ✅ Sửa từng vấn đề một và xác minh từng cái
- ✅ Tuân theo phong cách code hiện có của dự án
- ✅ Xác nhận với người dùng trước khi thay đổi lớn
- ✅ Ghi lại chi tiết bản sửa đầy đủ

### KHÔNG NÊN làm (Không khuyến nghị)

- ❌ Refactor quy mô lớn mà không xác nhận
- ❌ Bỏ qua design system hoặc hướng dẫn thương hiệu
- ❌ Các bản sửa bỏ qua hiệu năng
- ❌ Sửa nhiều vấn đề cùng lúc (khó xác minh)

---

## Xử lý sự cố

### Vấn đề: Không tìm thấy file style

1. Kiểm tra các dependency trong `package.json`
2. Cân nhắc khả năng dùng CSS-in-JS
3. Cân nhắc CSS được tạo ra lúc build
4. Hỏi người dùng về phương pháp viết style

### Vấn đề: Bản sửa không được phản ánh

1. Kiểm tra HMR của server phát triển có hoạt động không
2. Xóa cache trình duyệt
3. Build lại nếu dự án yêu cầu build
4. Kiểm tra các vấn đề về độ ưu tiên (specificity) của CSS

### Vấn đề: Bản sửa ảnh hưởng đến khu vực khác

1. Hoàn tác các thay đổi
2. Dùng selector cụ thể hơn
3. Cân nhắc dùng CSS Modules hoặc scoped style
4. Hỏi ý kiến người dùng để xác nhận phạm vi ảnh hưởng
