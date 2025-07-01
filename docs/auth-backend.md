# Autentikasi dan Otorisasi GTIP Menggunakan Gin

## Ringkasan

Pada aplikasi backend berbasis Golang menggunakan Gin, **GTIP** digunakan sebagai sistem autentikasi dan otorisasi. Konsepnya adalah menggunakan **middleware** untuk memverifikasi token serta memastikan role user sesuai sebelum mengakses endpoint tertentu.

## Contoh Implementasi

```go
authController := auth.NewAuthController(db)

routes.POST("",
    // Middleware autentikasi: memverifikasi token GTIP
    authController.GtipProtectedHandler,
    
    // Middleware otorisasi: memeriksa role pengguna
    authController.GtipRolesGuard(auth.RoleManageSuperAdmin, auth.RoleManageAdmin),
    
    // Handler akhir yang hanya bisa diakses jika lolos dua middleware di atas
    planController.CreatePlan,
)
```

## Penjelasan Middleware

### 1. `authController.GtipProtectedHandler`

Middleware ini memverifikasi bahwa request memiliki **token GTIP** yang valid. Biasanya ini dilakukan dengan cara:

* Mengecek token dari header Authorization.
* Memverifikasi token menggunakan public key GTIP.
* Menyimpan informasi user ke context (misalnya `userID`, `roles`, dll) jika token valid.

Jika token tidak valid atau tidak ada, maka request akan ditolak dengan status `401 Unauthorized`.

### 2. `authController.GtipRolesGuard(...)`

Middleware ini bertanggung jawab untuk **otorisasi** berdasarkan role. Middleware ini akan:

* Mengambil informasi role dari context (yang diisi oleh `GtipProtectedHandler`).
* Memeriksa apakah user memiliki salah satu dari role yang dibutuhkan (contoh: `RoleManageSuperAdmin`, `RoleManageAdmin`).
* Jika tidak cocok, request ditolak dengan status `403 Forbidden`.

### 3. `planController.CreatePlan (example)`

Handler utama yang akan dijalankan **hanya jika** kedua middleware sebelumnya berhasil. 
