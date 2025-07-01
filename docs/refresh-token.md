## Token Refresh v2

* **Endpoint:**
  `http://192.168.102.10:3101/api/v2/auth/access-token`

  * Tokens are returned in the **response body**

### Request Header

| Header          | Value                    |
| --------------- | ------------------------ |
| `Authorization` | `Bearer {refresh_token}` |

### Response Body

```json
{
    "accessToken": "jwt-token",
    "expiresIn": 3600,
    "refreshToken": "jwt-token",
    "refreshTokenExpiresIn": 2592000
}
```

---

## Token Refresh v2.1

* **Endpoint:**
  `http://192.168.102.10:3101/api/v2.1/auth/access-token`

  * Tokens are returned via **HTTP-only cookies** (recommended for web applications)

---


logout: `{API_URL_AUTH}/logout`,
profile: `{API_URL_AUTH}/profile`,
changePassword: `{API_URL_AUTH}/change-password`,
