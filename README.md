# 🧩 filejoin

Herhangi bir türdeki dosyayı (ZIP, video, ISO, vb.) byte seviyesinde
hızlı bir şekilde parçalara bölen veya parçaları geri birleştiren genel
amaçlı komut satırı aracı. Büyük dosyaları e-posta eki, USB bellek,
veya yükleme boyutu sınırlamalarına uyacak şekilde parçalamak için.

## Özellikler

- ✂️ Sabit boyuta göre bölme (`--size 50MB`) veya parça sayısına göre
  bölme (`--parts 4`)
- 🔗 Parçaları orijinal sırayla birleştirme
- 🔐 `verify` komutu ile parçaların birleşiminin orijinal dosyayla
  **SHA-256 hash bazında** birebir eşleştiğini doğrulama
- ⚡ Büyük dosyalarda da düşük bellek kullanımı (1MB'lık tamponlarla
  akış halinde okuma/yazma, dosyayı belleğe tamamen yüklemez)
- 🪶 Sıfır harici bağımlılık — sadece Go standart kütüphanesi

## Kurulum

```bash
go build -o filejoin .
```

## Kullanım

### Bölme

```bash
# Sabit boyuta göre böl (her parça en fazla 50MB)
filejoin split buyuk_dosya.zip --size 50MB --output-dir parcalar/

# Belirli sayıda parçaya eşit böl
filejoin split video.mp4 --parts 4 --output-dir parcalar/
```

### Birleştirme

```bash
filejoin merge parcalar/buyuk_dosya.zip.part000 parcalar/buyuk_dosya.zip.part001 \
  --output buyuk_dosya.zip

# Shell glob ile (sıralama önemlidir, part000, part001... şeklinde adlandırılır)
filejoin merge parcalar/buyuk_dosya.zip.part* --output buyuk_dosya.zip
```

### Doğrulama

```bash
# Parçaların birleşiminin orijinal dosyayla birebir aynı olduğunu doğrula
filejoin verify orijinal_dosya.zip parcalar/orijinal_dosya.zip.part*
```

| Komut | Açıklama |
|---|---|
| `split <dosya> --size <boyut> --output-dir <klasör>` | Sabit boyuta göre böl |
| `split <dosya> --parts <N> --output-dir <klasör>` | N parçaya eşit böl |
| `merge <parça...> --output <çıktı>` | Parçaları birleştir |
| `verify <orijinal> <parça...>` | Birleşimi orijinalle karşılaştır |

`--size` formatı: `50MB`, `1.5GB`, `500KB`, veya birim olmadan doğrudan byte.

## Örnek çıktı

```
$ filejoin split video.mp4 --size 100MB --output-dir parts/
  -> parts/video.mp4.part000 (100.0MB)
  -> parts/video.mp4.part001 (100.0MB)
  -> parts/video.mp4.part002 (47.3MB)

'video.mp4' (247.3MB), 3 parçaya bölündü -> 'parts'
Geri birleştirmek için: filejoin merge parts/video.mp4.part*.* --output video.mp4

$ filejoin verify video.mp4 parts/video.mp4.part*
✓ Doğrulama başarılı: parçalar birleştiğinde orijinal dosyayla birebir eşleşiyor.
```

## Test edilmiş doğruluk

Bu araç, 10MB'lık rastgele ikili veri ile **bölme → birleştirme →
SHA-256 hash karşılaştırması** döngüsünden geçirilmiş ve sonucun
orijinal dosyayla **bit-bit aynı** olduğu doğrulanmıştır.

## Lisans

MIT


---

> Made in [discord.gg/codeshare](https://discord.gg/codeshare) · [astra-dev.com.tr](https://astra-dev.com.tr)
