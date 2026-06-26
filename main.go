// filejoin: Herhangi bir türdeki dosyaları byte seviyesinde hızlı bir
// şekilde birleştiren veya belirli boyutta parçalara bölen genel amaçlı
// komut satırı aracı. Büyük dosyaları e-posta/USB gibi boyut
// sınırlamalarına uyacak şekilde parçalamak, veya parçalanmış dosyaları
// geri birleştirmek için kullanılır.
//
// Kullanım:
//
//	filejoin merge parca1.bin parca2.bin parca3.bin --output birlesik.bin
//	filejoin split buyuk_dosya.zip --size 50MB --output-dir parcalar/
//	filejoin split video.mp4 --parts 4 --output-dir parcalar/
//	filejoin verify birlesik.bin parca1.bin parca2.bin parca3.bin
package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const bufferSize = 1024 * 1024 // 1MB'lık parçalar halinde okuma/yazma

func main() {
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(1)
	}

	command := os.Args[1]
	args := os.Args[2:]

	switch command {
	case "merge":
		cmdMerge(args)
	case "split":
		cmdSplit(args)
	case "verify":
		cmdVerify(args)
	case "--help", "-h":
		printHelp()
	default:
		fmt.Fprintf(os.Stderr, "Bilinmeyen komut: '%s'\n\n", command)
		printHelp()
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Println("filejoin — genel amaçlı dosya birleştirme/bölme aracı\n")
	fmt.Println("Kullanım:")
	fmt.Println("  filejoin merge <parça...> --output <çıktı>")
	fmt.Println("  filejoin split <dosya> --size <boyut> --output-dir <klasör>")
	fmt.Println("  filejoin split <dosya> --parts <N> --output-dir <klasör>")
	fmt.Println("  filejoin verify <birleşik> <parça...>\n")
	fmt.Println("Örnekler:")
	fmt.Println("  filejoin merge part1.bin part2.bin --output full.bin")
	fmt.Println("  filejoin split video.mp4 --size 50MB --output-dir parts/")
	fmt.Println("  filejoin split video.mp4 --parts 4 --output-dir parts/")
}

func parseFlags(args []string, flagsWithValue map[string]bool) (map[string]string, []string) {
	flags := make(map[string]string)
	var positional []string

	for i := 0; i < len(args); i++ {
		name := strings.TrimLeft(args[i], "-")
		if flagsWithValue[name] {
			if i+1 < len(args) {
				flags[name] = args[i+1]
				i++
			}
		} else if !strings.HasPrefix(args[i], "-") {
			positional = append(positional, args[i])
		}
	}

	return flags, positional
}

func cmdMerge(args []string) {
	flags, positional := parseFlags(args, map[string]bool{"output": true})

	output := flags["output"]
	if output == "" || len(positional) == 0 {
		fmt.Fprintln(os.Stderr, "Kullanım: filejoin merge <parça...> --output <çıktı>")
		os.Exit(1)
	}

	outFile, err := os.Create(output)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Çıktı dosyası oluşturulamadı: %v\n", err)
		os.Exit(1)
	}
	defer outFile.Close()

	var totalBytes int64
	buf := make([]byte, bufferSize)

	for _, partPath := range positional {
		partFile, err := os.Open(partPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Hata: '%s' açılamadı: %v\n", partPath, err)
			os.Exit(1)
		}

		written, err := io.CopyBuffer(outFile, partFile, buf)
		partFile.Close()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Hata: '%s' kopyalanamadı: %v\n", partPath, err)
			os.Exit(1)
		}

		totalBytes += written
		fmt.Printf("  + %s (%s)\n", partPath, formatSize(written))
	}

	fmt.Printf("\n%d parça birleştirildi, toplam %s -> '%s'\n", len(positional), formatSize(totalBytes), output)
}

func cmdSplit(args []string) {
	flags, positional := parseFlags(args, map[string]bool{"size": true, "parts": true, "output-dir": true})

	if len(positional) == 0 {
		fmt.Fprintln(os.Stderr, "Kullanım: filejoin split <dosya> [--size <boyut>] [--parts <N>] --output-dir <klasör>")
		os.Exit(1)
	}

	inputPath := positional[0]
	outputDir := flags["output-dir"]
	if outputDir == "" {
		outputDir = "."
	}

	info, err := os.Stat(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Hata: '%s' okunamadı: %v\n", inputPath, err)
		os.Exit(1)
	}

	var partSize int64

	if flags["size"] != "" {
		partSize, err = parseSize(flags["size"])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Geçersiz --size değeri: %v\n", err)
			os.Exit(1)
		}
	} else if flags["parts"] != "" {
		numParts, err := strconv.Atoi(flags["parts"])
		if err != nil || numParts < 1 {
			fmt.Fprintln(os.Stderr, "Geçersiz --parts değeri, pozitif bir sayı olmalı.")
			os.Exit(1)
		}
		partSize = (info.Size() + int64(numParts) - 1) / int64(numParts) // yukarı yuvarlama
	} else {
		fmt.Fprintln(os.Stderr, "Hata: --size veya --parts belirtmelisiniz.")
		os.Exit(1)
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Çıktı klasörü oluşturulamadı: %v\n", err)
		os.Exit(1)
	}

	inFile, err := os.Open(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Dosya açılamadı: %v\n", err)
		os.Exit(1)
	}
	defer inFile.Close()

	baseName := filepath.Base(inputPath)
	partNum := 0
	var totalWritten int64

	for {
		partPath := filepath.Join(outputDir, fmt.Sprintf("%s.part%03d", baseName, partNum))
		partFile, err := os.Create(partPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Parça dosyası oluşturulamadı: %v\n", err)
			os.Exit(1)
		}

		written, err := io.CopyN(partFile, inFile, partSize)
		partFile.Close()
		totalWritten += written

		if written > 0 {
			fmt.Printf("  -> %s (%s)\n", partPath, formatSize(written))
			partNum++
		}

		if err == io.EOF {
			if written == 0 {
				os.Remove(partPath) // Son parça boşsa sil
			}
			break
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Hata: %v\n", err)
			os.Exit(1)
		}
	}

	fmt.Printf("\n'%s' (%s), %d parçaya bölündü -> '%s'\n", inputPath, formatSize(info.Size()), partNum, outputDir)
	fmt.Printf("Geri birleştirmek için: filejoin merge %s.part*.* --output %s\n", filepath.Join(outputDir, baseName), baseName)
}

func cmdVerify(args []string) {
	_, positional := parseFlags(args, map[string]bool{})

	if len(positional) < 2 {
		fmt.Fprintln(os.Stderr, "Kullanım: filejoin verify <birleşik> <parça...>")
		os.Exit(1)
	}

	original := positional[0]
	parts := positional[1:]

	originalHash, err := hashFile(original)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Hata: '%s' okunamadı: %v\n", original, err)
		os.Exit(1)
	}

	// Parçaları geçici olarak birleştirip hash'i karşılaştır
	tempFile, err := os.CreateTemp("", "filejoin-verify-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Geçici dosya oluşturulamadı: %v\n", err)
		os.Exit(1)
	}
	defer os.Remove(tempFile.Name())

	buf := make([]byte, bufferSize)
	for _, partPath := range parts {
		partFile, err := os.Open(partPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Hata: '%s' açılamadı: %v\n", partPath, err)
			os.Exit(1)
		}
		io.CopyBuffer(tempFile, partFile, buf)
		partFile.Close()
	}
	tempFile.Close()

	mergedHash, err := hashFile(tempFile.Name())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Hata: %v\n", err)
		os.Exit(1)
	}

	if originalHash == mergedHash {
		fmt.Println("✓ Doğrulama başarılı: parçalar birleştiğinde orijinal dosyayla birebir eşleşiyor.")
	} else {
		fmt.Println("✗ Doğrulama BAŞARISIZ: parçaların birleşimi orijinal dosyadan farklı!")
		fmt.Printf("  Orijinal hash: %s\n", originalHash)
		fmt.Printf("  Birleşim hash: %s\n", mergedHash)
		os.Exit(1)
	}
}

func hashFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hasher.Sum(nil)), nil
}

func formatSize(bytes int64) string {
	units := []string{"B", "KB", "MB", "GB", "TB"}
	size := float64(bytes)
	unitIndex := 0

	for size >= 1024 && unitIndex < len(units)-1 {
		size /= 1024
		unitIndex++
	}

	if unitIndex == 0 {
		return fmt.Sprintf("%dB", bytes)
	}
	return fmt.Sprintf("%.1f%s", size, units[unitIndex])
}

func parseSize(s string) (int64, error) {
	s = strings.TrimSpace(strings.ToUpper(s))
	multipliers := map[string]int64{
		"B": 1, "KB": 1024, "MB": 1024 * 1024, "GB": 1024 * 1024 * 1024,
	}

	for _, suffix := range []string{"GB", "MB", "KB", "B"} {
		if strings.HasSuffix(s, suffix) {
			numPart := strings.TrimSuffix(s, suffix)
			num, err := strconv.ParseFloat(numPart, 64)
			if err != nil {
				return 0, fmt.Errorf("geçersiz sayı: %s", numPart)
			}
			return int64(num * float64(multipliers[suffix])), nil
		}
	}

	num, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("geçersiz boyut formatı: %s (örnek: '50MB', '1GB')", s)
	}
	return num, nil
}
