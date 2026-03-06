# QR Code API

Generate QR codes from URLs using Go + Gin.

---

## Run

```bash
go mod tidy
go run ./cmd/server/main.go
# Server starts at http://localhost:8080
```

---

## Test in Postman

### 1. Health Check
| | |
|---|---|
| **Method** | `GET` |
| **URL** | `http://localhost:8080/health` |

---

### 2. Generate QR Code → get image URL
| | |
|---|---|
| **Method** | `POST` |
| **URL** | `http://localhost:8080/v1/qr/generate` |
| **Body** | raw → JSON |

```json
{
  "url": "https://example.com",
  "size": 256,
  "level": "M"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "image_url": "http://localhost:8080/qrcodes/qr_a1b2c3d4.png",
    "filename": "qr_a1b2c3d4.png"
  }
}
```
> 💡 Open the `image_url` in your browser to see the QR code.

---

### 3. Get QR Code as PNG directly
| | |
|---|---|
| **Method** | `GET` |
| **URL** | `http://localhost:8080/v1/qr/image?url=https://example.com&size=256` |

> 💡 In Postman, click **"Save Response → Save to a file"** to download the PNG.

---

## Parameters

| Field   | Required | Default | Options          |
|---------|----------|---------|------------------|
| `url`   | ✅       | —       | any valid URL    |
| `size`  | ❌       | `256`   | any pixel value  |
| `level` | ❌       | `M`     | `L` `M` `Q` `H` |
