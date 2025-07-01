# Account Hub

## Endpoints

* **v1:**
  `http://192.168.102.10:8120/sign-in`

  * Uses lifetime token (no-refresh)

* **v2:**
  `http://192.168.102.10:8120/sign-in/v2`

  * Uses short-lived tokens (`access_token` and `refresh_token`)

## Query Parameters

| Parameter      | Type   | Description                   |
| -------------- | ------ | ----------------------------- |
| `app_id`       | UUID   | Unique identifier for the app |
| `redirect_uri` | URI    | URI to redirect after sign-in |
| `state`        | String | 12-character random string    |

---

## Response

`{redirect_uri}?token={token}&state={state}`

## Query Parameters

| Parameter      | Type   | Description                                                 |
| -------------- | ------ | ----------------------------------------------------------- |
| `token`        | String | access_token for v1, refresh_token for v2                   |
| `state`        | String | 12-character random string (should be identical ad request) |

---

