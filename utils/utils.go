package utils

import (
	"aoi/assets"
	"aoi/model"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func BatchSNFromSN(SN string) string {
	if len(SN) < 5 {
		return ""
	}
	return SN[:len(SN)-5]
}

func ValidateGenerateRequest(data model.GenerateRequestObject) error {
	var errs []string
	if data.Machine == "" {
		errs = append(errs, "Machine is required")
	}
	if data.Model == "" {
		errs = append(errs, "Model is required")
	}
	if data.SideAB == "" {
		errs = append(errs, "SideAB is required")
	}
	if data.Lane == "" {
		errs = append(errs, "Lane is required")
	}
	if data.SN == "" {
		errs = append(errs, "SN is required")
	}
	if data.LotSize == 0 {
		errs = append(errs, "LotSize is required")
	}
	if data.PcsPerBoard == 0 {
		errs = append(errs, "PcsPerBoard is required")
	}
	if data.Line == "" {
		errs = append(errs, "Line is required")
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, ", "))
	}
	return nil
}

func GetTemplate(name string) (string, error) {
	dir := filepath.Join("templates", name)

	entries, err := assets.Templates.ReadDir(dir)
	if err != nil {
		return "", err
	}

	if len(entries) == 0 {
		return "", fmt.Errorf("no template file found")
	}

	if len(entries) > 1 {
		return "", fmt.Errorf("expected 1 template file, found %d", len(entries))
	}

	entry := entries[0]
	if entry.IsDir() {
		return "", fmt.Errorf("template is a directory")
	}

	data, err := assets.Templates.ReadFile(filepath.Join(dir, entry.Name()))
	if err != nil {
		return "", err
	}

	return string(data), nil
}

func TemplateTxtToArray(template string, delimiter string) ([]string, error) {
	// Normalize line endings to \n first
	template = strings.ReplaceAll(template, "\r\n", "\n")
	template = strings.ReplaceAll(template, "\r", "\n")

	// Debug: log template info
	fmt.Printf("TemplateTxtToArray - length: %d, delimiter: %q, first 100 chars: %q\n", len(template), delimiter, template[:min(100, len(template))])

	lines := strings.Split(template, delimiter)
	// remove empty lines
	var result []string
	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			result = append(result, strings.TrimSpace(line))
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("no valid lines found")
	}
	return result, nil
}

func TemplateCsvToArray(template string) ([][]string, error) {
	// Normalize line endings to \n first
	template = strings.ReplaceAll(template, "\r\n", "\n")
	template = strings.ReplaceAll(template, "\r", "\n")

	// Debug: log template length and first 100 chars
	fmt.Printf("Template length: %d, first 100 chars: %q\n", len(template), template[:min(100, len(template))])

	reader := csv.NewReader(strings.NewReader(template))
	records, err := reader.ReadAll()
	fmt.Printf("Records: %v\n", records)
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("no valid lines found")
	}
	return records, nil
}

func MapDataToTemplate(template []string, data model.GenerateRequestObject, sn string) (string, error) {
	template[0] = data.Model
	template[1] = data.Model
	template[2] = sn
	template[3] = data.Line
	template[8] = data.Lane
	template[10] = time.Now().Format("02012006150405")
	return strings.Join(template, ","), nil
}

func FindChunk(lotSize, chunk, numb int) ([]int, error) {
	if lotSize <= 0 || chunk <= 0 {
		return nil, errors.New("lotSize and chunk must be greater than 0")
	}

	if numb < 1 || numb > lotSize {
		return nil, errors.New("numb is out of range")
	}

	group := (numb - 1) / chunk

	start := group*chunk + 1
	end := min(start+chunk-1, lotSize)

	result := make([]int, 0, end-start+1)
	for i := start; i <= end; i++ {
		result = append(result, i)
	}

	return result, nil
}

func SNToBoard(batch int, chunk int, SN string) ([]string, error) {
	if batch <= 0 || chunk <= 0 {
		return nil, errors.New("batch and chunk must be greater than 0")
	}
	//batch SN from SN
	batchSN := BatchSNFromSN(SN)
	if len(batchSN) == 0 {
		return nil, errors.New("invalid batch SN")
	}
	//sn index from SN
	snIndex, err := strconv.Atoi(SN[len(SN)-5:])
	if err != nil {
		return nil, err
	}
	//find chunk that contains sn index
	chunkNum, err := FindChunk(batch, chunk, snIndex)
	if err != nil {
		return nil, err
	}
	//convert chunk number to string
	var result []string
	for _, v := range chunkNum {
		result = append(result, fmt.Sprintf("%s%05d", batchSN, v))
	}
	return result, nil
}

// set Desktop/output as default output path
func GetDefaultOutputPath(machine string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	outputPath := filepath.Join(home, "Desktop", "output", machine)

	if err := os.MkdirAll(outputPath, 0755); err != nil {
		return "", err
	}

	return outputPath, nil
}

// write to file
func WriteFile(path string, content, fileName string) error {
	return os.WriteFile(filepath.Join(path, fileName), []byte(content), 0644)
}

// write csv
func WriteCsv(path string, content [][]string, fileName string) error {
	file, err := os.Create(filepath.Join(path, fileName))
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	for _, record := range content {
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}

// check folder existed
func FolderExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false // Thư mục/File hoàn toàn không tồn tại
		}
		// Có lỗi khác xảy ra (ví dụ: bị chặn quyền truy cập - Permission Denied)
		return false
	}

	// Đảm bảo đường dẫn này là một thư mục chứ không phải là một file thường
	return info.IsDir()
}
