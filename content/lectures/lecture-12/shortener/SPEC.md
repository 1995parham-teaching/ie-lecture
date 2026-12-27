# URL shortener

Links live in memory. The server listens on `:$PORT` (default 8080).

| Request                                                 | Success                                                        | Errors             |
| ------------------------------------------------------- | -------------------------------------------------------------- | ------------------ |
| `POST /links` with `{"url": "...", "code": "optional"}` | 201, `Location: /links/{code}`, body `{"code", "url", "hits"}` | 400, 409, 413, 422 |
| `GET /{code}`                                           | 302 to the URL, adds one to `hits`                             | 404                |
| `GET /links/{code}`                                     | 200, body `{"code", "url", "hits"}`                            | 404                |
| `DELETE /links/{code}`                                  | 204                                                            | 404                |

- 400: the body is not valid JSON.
- 409: the code is taken.
- 413: the body is larger than 4 KiB.
- 422: the URL is not absolute `http` or `https`, or the code is not 4 to 16 characters of `[A-Za-z0-9]`.
- A generated code has 7 characters and comes from `crypto/rand`.
- Every error body is `{"error": "message"}` with `Content-Type: application/json`.
- `hits` is exact when many clients follow the link at the same time.
