# The coverage table

One row for each endpoint, one column for each caller. Replace the roles
with the roles of the service. The rows below are invented.

| Endpoint | No credential | Customer, own | Customer, another | Staff | Admin |
|---|---|---|---|---|---|
| `GET /orders/{id}` | refused 401 | allowed | allowed, finding 1 | allowed | allowed |
| `GET /admin/reports` | refused 401 | allowed, finding 2 | not applicable | allowed, finding 2 | allowed |
| `POST /orders/{id}/refund` | refused 401 | refused 403 | refused 403 | not tried | not tried |

A cell holds the result that came back: `allowed` or `refused` with the
status, `not tried`, `not reachable` or `not applicable`. A result read
from the code and not run adds `from the code`. A cell that lets in a
caller who may not be there names its finding.

A second table holds each secret.

| Secret | Used again | Used after expiry | Guesses limited | Ends with a new password |
|---|---|---|---|---|
| Reset token | works, finding 3 | not tried | not applicable | not applicable |
| Session token | not applicable | refused 401 | not applicable | works, finding 4 |
| One time code | refused 400 | refused 400 | no limit, finding 5 | not applicable |
