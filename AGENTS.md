# Chỉ dẫn cho AI agent

Nguồn chuẩn duy nhất cho mọi agent (Claude Code, Cursor, Codex, Copilot). `CLAUDE.md` chỉ import file này. Không viết convention ở nơi khác.

Chạy lệnh từ thư mục của từng dự án. Đọc `AGENTS.md` của dự án trước khi sửa code trong đó.

## Phân tầng context

- **L0** — file này: nguyên tắc chung, git, vòng đời task.
- **L1** — `<dự án>/AGENTS.md`: stack, lệnh, rule luôn áp dụng, index sang L2.
- **L2** — `docs/rules/*.md` (root: dùng chung; `<dự án>/docs/rules/`: riêng dự án), `<dự án>/docs/adr/`: rule chi tiết, chỉ đọc khi task liên quan.
- **Memory** — `memory/`: ngữ cảnh và trạng thái chung, được commit.

Rule ở tầng dưới cụ thể hơn và được ưu tiên khi mâu thuẫn với tầng trên. Mâu thuẫn không rõ ràng thì hỏi trước.

## Nguyên tắc code

Trước khi viết, sửa hoặc refactor code, đọc [`docs/rules/coding-guidelines.md`](docs/rules/coding-guidelines.md): nêu giả định, giữ code đơn giản, sửa đúng phạm vi, xác minh kết quả. Ngoài ra:

- **Không viết comment mới trong code** (Go, SQL, TS, Makefile…); giải thích đưa vào PR hoặc `docs/`. Không tự xoá comment có sẵn.
- **Không hardcode:** dùng config/constant/token sẵn có.
- **Không sửa tay file generate:** sqlc, `wire_gen.go`, `ios/`, `android/`, block `nextjs-agent-rules`.
- **Không nâng dependency** như tác dụng phụ của task.

## Git và PR

- Branch: `feat/<mô-tả-kebab>` hoặc `refactor/<mô-tả-kebab>`, tách từ `develop`. PR base là `develop`.
- Commit theo Conventional Commits, có scope khi chỉ chạm một dự án: `feat(web): ...`, `docs(api): ...`.
- Không push lên `main`. Không commit secret (`.env`).
- PR theo [`.github/PULL_REQUEST_TEMPLATE.md`](.github/PULL_REQUEST_TEMPLATE.md).

## Memory chung

| File | Nội dung |
|---|---|
| [`memory/project-context.md`](memory/project-context.md) | Sản phẩm, đối tượng, tính năng |
| [`memory/status.md`](memory/status.md) | Trạng thái từng dự án, việc đang làm, việc tiếp theo |
| [`memory/decisions.md`](memory/decisions.md) | Quyết định đã chốt nhưng chưa thành rule |
| [`memory/lessons.md`](memory/lessons.md) | Lỗi agent hay mắc và cách tránh |

Mục trong `decisions.md`/`lessons.md` đã ổn định thì chuyển thành rule ở L1/L2 rồi xoá khỏi memory. Memory cá nhân của từng tool chỉ giữ sở thích riêng; điều cả team cần biết phải nằm trong repo.

## Vòng đời task

1. **Bắt đầu:** đọc `memory/status.md`, `memory/lessons.md`, rồi `AGENTS.md` của dự án liên quan và các file L2 mà index chỉ tới.
2. **Trong lúc làm:** gặp quyết định chưa có rule thì hỏi user; chốt xong ghi 1 dòng vào `memory/decisions.md`.
3. **Kết thúc (trước khi commit):**
   - Trạng thái dự án thay đổi → cập nhật `memory/status.md`.
   - Bị user sửa một lỗi có thể lặp lại → thêm 1 dòng vào `memory/lessons.md`.
   - Đổi convention → sửa đúng file rule L1/L2, không ghi vào memory.
   - Báo cáo: hành vi thay đổi, file đã sửa, lệnh đã chạy và kết quả, hạn chế/rủi ro còn lại.
4. **Task dài, phải tách phiên:** ghi tiến độ và bước tiếp theo vào mục "Đang làm" của `memory/status.md` trước khi dừng.

## Skills và agents

- Skills: `.github/skills/` (Copilot). `.claude/skills` là symlink tới đó — chỉ sửa ở `.github/skills/`.
- Custom agent của Copilot: `.github/agents/`.
