---
name: git-commit
description: 'Dùng skill này khi người dùng muốn tạo một Git commit hoặc tách thay đổi thành nhiều commit. Cũng dùng khi người dùng gõ "/commit" hoặc yêu cầu một conventional commit. Skill sẽ kiểm tra diff, stage các file liên quan, viết commit message theo Conventional Commits và chạy git commit. Không dùng khi người dùng chỉ muốn commit message mà không commit. Không dùng để push, mở pull request, rebase hoặc thay đổi lịch sử commit.'
license: MIT
compatibility: 'Yêu cầu Git. Tùy chọn `--resolved` của `git add` yêu cầu Git 2.56 trở lên. Các phiên bản cũ hơn dùng phương án dự phòng ở bước 3.'
allowed-tools: shell(git:*)
---

# Git Commit với Conventional Commits

Tạo các Git commit tuân theo đặc tả [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/). Xác định type, scope và summary từ diff.

## Định dạng message

```text
<type>(<scope>): <summary>

<body>

<footer>
```

- Scope, body và footer là tùy chọn. Nếu không có scope, viết `<type>: <summary>`.
- Viết summary ở thể mệnh lệnh (imperative): "add", không phải "added" hay "adds".
- Giữ dòng đầu tiên tối đa 72 ký tự. Không đặt dấu chấm ở cuối.
- Trong body, nêu cái gì đã thay đổi và tại sao.
- Viết mỗi footer dưới dạng `Token: value` hoặc `Token #value`, ví dụ `Refs: #456` hoặc `Closes #123`. Conventional Commits chấp nhận cả hai dạng, nhưng Git chỉ đọc `Token: value` như một trailer. Trong token, dùng `-` thay cho khoảng trắng.

## Các type

Conventional Commits chỉ định nghĩa `feat` và `fix`. Các type khác đến từ quy ước Angular ([`@commitlint/config-conventional`](https://github.com/conventional-changelog/commitlint/tree/master/%40commitlint/config-conventional)). Nếu repository có danh sách riêng, hãy dùng danh sách đó.

| Type       | Dùng cho                                              |
| ---------- | ----------------------------------------------------- |
| `feat`     | Một tính năng mới                                     |
| `fix`      | Sửa lỗi                                               |
| `docs`     | Chỉ thay đổi tài liệu                                 |
| `style`    | Chỉ định dạng, không thay đổi logic                   |
| `refactor` | Thay đổi code không phải tính năng hay sửa lỗi        |
| `perf`     | Cải thiện hiệu năng                                   |
| `test`     | Thêm hoặc thay đổi test                               |
| `build`    | Hệ thống build hoặc các dependency                    |
| `ci`       | Cấu hình CI                                           |
| `chore`    | Các công việc bảo trì khác                            |
| `revert`   | Revert một commit trước đó                            |

## Breaking Changes (thay đổi phá vỡ tương thích)

Đặt `!` trước dấu hai chấm, hoặc thêm footer `BREAKING CHANGE:`. Viết token bằng chữ hoa. `BREAKING-CHANGE:` cũng đúng.

```text
feat(api)!: remove the v1 endpoints

BREAKING CHANGE: Clients must use the v2 endpoints.
```

## Quy trình

### 1. Đọc các quy tắc của repository

Tìm các quy tắc commit trước khi viết message:

- Cấu hình commitlint, ví dụ `commitlint.config.js` hoặc `.commitlintrc.json`.
- `CONTRIBUTING.md`.
- Các message gần đây: `git log --oneline -10`.

Nếu quy tắc của repository khác với skill này, hãy dùng quy tắc của repository.

### 2. Kiểm tra các thay đổi

```bash
git status --porcelain
git diff --staged
git diff
```

Nếu không có thay đổi nào, chạy các bước kiểm tra ở đầu bước 3. Nếu tìm thấy `MERGE_HEAD`, hãy tiếp tục. Nếu không, báo cho người dùng những gì `git status --long` hiển thị. Không tạo commit rỗng.

### 3. Stage các file

Trước hết, kiểm tra xem có thao tác nào đang diễn ra không. Chạy từng lệnh riêng lẻ. Không nối chúng bằng `&&`. Trong thư mục con, chạy mọi lệnh ở bước này dưới dạng `git -C <root> ...`. `git rev-parse --show-toplevel` in ra thư mục gốc.

```bash
git rev-parse -q --verify --symbolic-full-name MERGE_HEAD
git rev-parse -q --verify --symbolic-full-name CHERRY_PICK_HEAD
git rev-parse -q --verify --symbolic-full-name REVERT_HEAD
git diff --name-only --diff-filter=U --no-relative
git status --long
```

Lệnh `rev-parse` in ra tên ref nếu thao tác tương ứng đang diễn ra. Nếu không, lệnh không in gì và thoát với status 1. Lệnh `git diff` liệt kê các file chưa merge (unmerged). Nó tìm ra các xung đột không có ref, ví dụ từ `git stash pop`. `git status --long` hiển thị các trường hợp còn lại.

**Nếu có thao tác đang diễn ra hoặc có file unmerged**, không unstage file. Không tách commit. Index chứa kết quả của thao tác đó. Nếu bạn unstage một file, Git sẽ bỏ các thay đổi của phía bên kia hoặc xóa một mục xung đột.

- Dừng lại và báo cho người dùng nếu `git status --long` hiển thị "rebase in progress", "You are in the middle of an am session", "Cherry-pick currently in progress" hoặc "Revert currently in progress".
- Chạy `git status --porcelain=v2`. Dòng bắt đầu bằng `u` là một file unmerged. Bạn chỉ có thể tự giải quyết file đó nếu thỏa mãn tất cả điều kiện sau:
  - Dòng bắt đầu bằng `u UU N...` hoặc `u AA N...`.
  - Mỗi mode trên dòng là `100644`, `100755` hoặc `000000`.
  - `git diff --no-relative` không hiển thị `Binary files differ` cho file đó.
- Hỏi người dùng cách giải quyết tất cả các file unmerged còn lại. Git không thể tìm thấy conflict marker trong các file này. `git add --resolved` và các bước kiểm tra bên dưới sẽ stage các file này mà không có cảnh báo. Chỉ stage từng file sau khi người dùng đã giải quyết: `git add -- <path>`.
- Với Git 2.56 trở lên, stage các file bạn có thể giải quyết bằng `git add --resolved -- <paths>`.
- Với Git cũ hơn, kiểm tra các file đó rồi stage chúng:

```bash
git diff --check -- path/to/file1 path/to/file2
git add -- path/to/file1 path/to/file2
```

- Chỉ stage các file nếu `git diff --check` không tìm thấy dòng "leftover conflict marker" nào. Bỏ qua các cảnh báo về khoảng trắng từ nhánh kia.
- Sau đó, với bất kỳ phiên bản Git nào, chạy `git diff --name-only --no-relative` và `git ls-files --others --exclude-standard`. Chúng liệt kê các thay đổi ở những file khác. Bỏ qua các file vẫn còn unmerged.
- Hiển thị các đường dẫn này cho người dùng. Hỏi xem chúng có thuộc về commit hay không. Chỉ stage các đường dẫn đã được chấp thuận bằng `git add -- <paths>`.
- Git đặt trong dấu nháy một số đường dẫn, ví dụ đường dẫn có ký tự không phải ASCII. `git add` sẽ lỗi với đường dẫn đã được đặt trong dấu nháy. Hãy hỏi người dùng về các file này.

**Nếu không có thao tác nào đang diễn ra và không có file unmerged**, mỗi commit chỉ chứa một thay đổi logic. Nếu các file đã stage chứa nhiều hơn một thay đổi, trước tiên unstage các file của những thay đổi khác. Sau đó stage các file cho thay đổi này:

```bash
git reset -q -- path/to/other-file1 path/to/other-file2
git add -- path/to/file1 path/to/file2
git add -- '*.test.*'
git add -- src/components/
```

- Đặt glob trong dấu nháy. Nếu không có dấu nháy, shell sẽ mở rộng glob và không tìm thấy các file trong thư mục con.
- Không dùng `git add -p` hoặc `git add -i`. Các lệnh này chờ người dùng nhập liệu.
- Kiểm tra danh sách file đã stage bằng `git diff --staged --name-only`. Không commit các bí mật (secret), ví dụ file `.env`, `credentials.json` hoặc private key.

### 4. Viết message

Xác định từng phần từ diff:

- **Type**: Loại thay đổi.
- **Scope**: Module hoặc khu vực mà thay đổi ảnh hưởng đến.
- **Summary**: Điều gì đã thay đổi, trong một dòng.

### 5. Commit

Khi bước 3 tìm thấy `MERGE_HEAD`, `CHERRY_PICK_HEAD` hoặc `REVERT_HEAD`, chạy `git commit --no-edit` không kèm đường dẫn và không có tùy chọn `--cleanup`. Cách này giữ nguyên message mà Git đã chuẩn bị. Không viết message `-m` mới. Message có thể giữ các dòng chú thích `Conflicts:` của Git. Đừng xóa chúng.

Trong tất cả các trường hợp khác:

Mỗi đoạn dùng một tùy chọn `-m` riêng. Git sẽ đặt một dòng trống giữa các đoạn. Lệnh này hoạt động trong Bash, PowerShell và các shell khác.

```bash
git commit -m "feat(auth): add token refresh"
git commit -m "fix(parser): accept empty input" -m "An empty file caused a crash." -m "Closes: #123"
```

Với message dài, ghi message vào một file tạm. Sau đó chạy `git commit -F <file>`.

### 6. Đảm bảo commit đúng

```bash
git log -1 --stat --first-parent
git status --porcelain
```

## Quy tắc an toàn

- Không thay đổi cấu hình Git.
- Không dùng `--no-verify` trừ khi người dùng yêu cầu. Hook có thể nằm trong `.git/hooks` hoặc trong cấu hình Git.
- Nếu hook thất bại, Git sẽ không tạo commit. Hãy sửa lỗi, stage lại các file và chạy lại đúng lệnh `git commit` đó. Không dùng `--amend`, vì nó thay đổi commit trước đó.
- Không thay đổi lịch sử commit trừ khi người dùng yêu cầu. Không dùng `git reset --hard`, `git rebase` hoặc lệnh thử nghiệm `git history`.
- Không push trừ khi người dùng yêu cầu. Không force push lên nhánh mặc định.
