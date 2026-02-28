# SL's Aztec Ticket

This weekend project started from pure curiosity while I was digging into the content of the bus ticket that's displayed in the SL (the public transport operator in Stockholm) app on my phone every morning. On the surface, a SL ticket is just a 2D barcode on your phone. SL uses Aztec 2D barcodes to encode ticket information securely on users’ devices. The tickets are secure by design meaning they can not be altered to change ticket type or ticket expiry.

## 1. Ticket Overview

An Aztec ticket consists of a **compressed CBOR map** containing:

1. **Ticket payload** (signed)  
2. **Device metadata**  
3. **Signature**

All ticket data is ultimately **deflated (zlib)** before rendering as an Aztec barcode.

---

## 2. Top-Level Structure

```

CBOR Map
├─ "v": Version (string, base64("1"))
├─ "p": CBOR Binary
│   └─ CBOR Array
│       ├─ Header Map (CBOR Map)
│       ├─ Ticket Bundle (CBOR Binary)
│       └─ Device Signature (CBOR Binary)

```

- `"v"` – Ticket format version.  
- `"p"` – Encapsulates the ticket data array.

---

## 3. Ticket Payload Array (`"p"`)

The CBOR array contains three elements:

1. **Header Map**  
   CBOR Map containing device and cryptographic metadata. This is set by the SL app where the `t` value updates every 10 seconds & a new aztec code is generated. Fields are:

```
"did": Base64(deviceId)
"t": currentTime (ISO 8601 string)
"kid": keyId (byte array)
"alg": "HS256"
"app": "11" (hardcoded platform identifier)

```

2. **Ticket Bundle (mtb)**  
   This comes pre-signed from the server and is not altered by the SL client app.
   CBOR Map with the following key structure:

| Key       | Description |
|-----------|-------------|
| `alg`     | Signature algorithm for the ticket bundle (`"ES256"`). |
| `dsp`     | Data service provider (`"11"`). |
| `iid`     | Issuer ID (`"11"`). |
| `kid`     | Key ID used to sign the ticket bundle. |
| `miv`     | Message/Bundle version |
| `nbf`     | Not-before timestamp, indicating ticket validity start (ISO 8601 format). |
| `11` | A numeric identifier probably equal to the platform ID. The key maps to an array of **ticket entries**. |
| **Ticket entry fields** | Nested map for individual ticket data: |
| `c_tc`    | Ticket validity string combining start/end times and other info. |
| `c_vn`    | Version number of this ticket entry. |
| `c_vt`    | Ticket type/version code. |
| `c_md`    | Array of content metadata objects. Contains: |
|           | - `pds`: Array of product or pass identifiers (e.g., `"SL_VT26_SKOLA_YOUTH"`). |
|           | - `tpc`: Array of type-category mappings, with `cat` = category code, `tra` = travel type code. |
|  | - `tid`:  Ticket instance ID. |
| | - `toi`:      Ticket issuance timestamp (ISO 8601). |
| | - `tri`:      Ticket reference ID. Equal to your user ID |



- The **Ticket Bundle** is stored as **CBOR binary** inside the payload array.


3. **Device Signature**  
   Cryptographic signature over `[Header Map, Ticket Bundle]` using the deviceKey which is a key rotating every month or so, received from the server.
   
```
HMAC-SHA256(key=deviceKey, message=CBOR Array(Header Map, Ticket Bundle))

```

- Uses standard `HmacSHA256`.
- Encoded as CBOR Binary in the payload array.


## 4. Compression

The final CBOR binary of the top-level map is **deflated** using zlib before encoding into the Aztec barcode.

## 5. A script
I created a golang script to print the content of a ticket. Set the `dataHex` variable to the aztec data (hex).

```
go mod tidy
go run sl.go
```