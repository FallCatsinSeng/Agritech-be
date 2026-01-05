# Cara Import Postman Collection

## 1. Import ke Postman

1. Buka Postman
2. Click **Import** (kiri atas)
3. Pilih **File** → Browse ke `Agritech.postman_collection.json`
4. Click **Import**

## 2. Testing Flow

### A. Register & Login
1. **Register - Petani** → Token auto-save
2. **Register - Buyer** → Token auto-save
3. **Login** → Gunakan salah satu email

### B. Product Management (Petani/Admin)
1. **Create Product** → Pastikan sudah login sebagai petani/admin
2. **List Products** → Public, tidak perlu token
3. **Update Product** → Perlu token petani/admin
4. **Delete Product** → Perlu token admin only

### C. Shipping & Order (Buyer)
1. **Get Shipping Estimate** → Public
2. **Checkout** → Perlu login sebagai buyer
3. **Get Order Status** → Check pool formation
4. **Confirm Pool** → Konfirmasi pool

## 3. Environment Variables

Collection sudah pakai variables:
- `{{base_url}}`: `http://localhost:3000/api/v1`
- `{{token}}`: Auto-set saat login/register

## 4. Auto Token Management

Setiap kali login/register berhasil, token JWT otomatis tersimpan di variable `{{token}}` dan akan dipakai untuk request berikutnya.

## 5. Testing dengan Role Berbeda

**Petani:**
```
1. Register - Petani
2. Create Product (akan sukses)
```

**Buyer:**
```
1. Register - Buyer
2. Create Product (akan error 403 Forbidden)
3. Checkout (akan sukses)
```

**Admin:**
```
1. Register - Admin
2. Delete Product (akan sukses)
```

## 6. Troubleshooting

- **401 Unauthorized**: Token belum ada/expired, login lagi
- **403 Forbidden**: Role tidak sesuai, cek role di JWT
- **404 Not Found**: ID salah atau resource tidak ada
