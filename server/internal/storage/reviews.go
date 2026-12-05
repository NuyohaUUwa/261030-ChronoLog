package storage

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

var (
	ErrReviewNotFound  = errors.New("复盘记录不存在")
	ErrInvalidReviewID = errors.New("无效的复盘 ID，拒绝路径穿越")
)

type ReviewFrontMatter struct {
	ID                 string `yaml:"id" json:"id"`
	Title              string `yaml:"title" json:"title"`
	Template           string `yaml:"template" json:"template"` // weekly_report | daily_summary | personal_review
	StartDate          string `yaml:"start_date" json:"start_date"`
	EndDate            string `yaml:"end_date" json:"end_date"`
	Tag                string `yaml:"tag,omitempty" json:"tag,omitempty"`
	CustomPrompt       string `yaml:"custom_prompt,omitempty" json:"custom_prompt,omitempty"`
	NoteCount          int    `yaml:"note_count" json:"note_count"`
	TodoCompletedCount int    `yaml:"todo_completed_count" json:"todo_completed_count"`
	TodoPendingCount   int    `yaml:"todo_pending_count" json:"todo_pending_count"`
	CreatedAt          string `yaml:"created_at" json:"created_at"`
	UpdatedAt          string `yaml:"updated_at" json:"updated_at"`
}

type Review struct {
	ReviewFrontMatter `yaml:",inline"`
	Content           string `yaml:"-" json:"content"`
}

type ReviewStore struct {
	baseDataDir string
	userLocks   sync.Map // safeEmail -> *sync.Mutex
}

func NewReviewStore(baseDataDir string) *ReviewStore {
	return &ReviewStore{
		baseDataDir: baseDataDir,
	}
}

func (s *ReviewStore) getUserLock(safeEmail string) *sync.Mutex {
	val, _ := s.userLocks.LoadOrStore(safeEmail, &sync.Mutex{})
	return val.(*sync.Mutex)
}

// ValidateReviewID 严格校验复盘 ID，复用笔记 ID 规则杜绝路径穿越
func ValidateReviewID(reviewID string) error {
	if err := ValidateNoteID(reviewID); err != nil {
		return ErrInvalidReviewID
	}
	return nil
}

// GenerateReviewID 生成格式为 rev_YYYYMMDD_HHMMSS_xxxx 的唯一复盘 ID
func GenerateReviewID(t time.Time) string {
	b := make([]byte, 2)
	_, _ = rand.Read(b)
	randSuffix := hex.EncodeToString(b)
	return fmt.Sprintf("rev_%s_%s", t.Format("20060102_150405"), randSuffix)
}

// GenerateReviewID 生成格式为 rev_YYYYMMDD_HHMMSS_xxxx 的唯一复盘 ID（便捷方法）
func (s *ReviewStore) GenerateReviewID(t time.Time) string {
	return GenerateReviewID(t)
}

// GetUserReviewsDir 获取用户的 reviews 根目录
func (s *ReviewStore) GetUserReviewsDir(email string) (string, error) {
	safeEmail, err := SanitizeEmail(email)
	if err != nil {
		return "", err
	}
	return filepath.Join(s.baseDataDir, "users", safeEmail, "reviews"), nil
}

// GetReviewFilePath 安全解析单条复盘的绝对文件路径并校验路径隔离
func (s *ReviewStore) GetReviewFilePath(email, reviewID string) (string, error) {
	safeEmail, err := SanitizeEmail(email)
	if err != nil {
		return "", err
	}
	if err := ValidateReviewID(reviewID); err != nil {
		return "", err
	}

	userReviewsDir := filepath.Join(s.baseDataDir, "users", safeEmail, "reviews")
	targetPath := filepath.Clean(filepath.Join(userReviewsDir, reviewID+".md"))

	rel, err := filepath.Rel(userReviewsDir, targetPath)
	if err != nil || strings.HasPrefix(rel, "..") || rel == "." {
		return "", ErrInvalidReviewID
	}
	return targetPath, nil
}

// SaveReview 原子持久化复盘 Markdown + YAML FrontMatter 文件
func (s *ReviewStore) SaveReview(email string, review *Review) error {
	if review == nil {
		return errors.New("复盘对象不能为空")
	}
	safeEmail, err := SanitizeEmail(email)
	if err != nil {
		return err
	}
	targetPath, err := s.GetReviewFilePath(safeEmail, review.ID)
	if err != nil {
		return err
	}

	mu := s.getUserLock(safeEmail)
	mu.Lock()
	defer mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return fmt.Errorf("创建复盘目录失败: %w", err)
	}

	return s.writeReviewAtomicUnderLock(targetPath, review)
}

func (s *ReviewStore) writeReviewAtomicUnderLock(targetPath string, review *Review) error {
	reviewsDir := filepath.Dir(targetPath)

	fmBytes, err := yaml.Marshal(&review.ReviewFrontMatter)
	if err != nil {
		return fmt.Errorf("序列化复盘 FrontMatter 失败: %w", err)
	}

	var buf bytes.Buffer
	buf.WriteString("---\n")
	buf.Write(fmBytes)
	buf.WriteString("---\n\n")
	buf.WriteString(strings.TrimSpace(review.Content))
	buf.WriteString("\n")

	tmpPath := filepath.Join(reviewsDir, fmt.Sprintf(".%s_%d.tmp", review.ID, time.Now().UnixNano()))

	f, err := os.OpenFile(tmpPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("创建临时复盘文件失败: %w", err)
	}

	if _, err := f.Write(buf.Bytes()); err != nil {
		f.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("写入临时复盘文件失败: %w", err)
	}

	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("复盘文件刷盘失败: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("关闭临时复盘文件失败: %w", err)
	}

	if err := os.Rename(tmpPath, targetPath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("原子替换复盘文件失败: %w", err)
	}

	return nil
}

// GetReview 读取并解析单条复盘记录
func (s *ReviewStore) GetReview(email, id string) (*Review, error) {
	safeEmail, err := SanitizeEmail(email)
	if err != nil {
		return nil, err
	}
	targetPath, err := s.GetReviewFilePath(safeEmail, id)
	if err != nil {
		return nil, err
	}

	mu := s.getUserLock(safeEmail)
	mu.Lock()
	defer mu.Unlock()

	data, err := os.ReadFile(targetPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrReviewNotFound
		}
		return nil, err
	}

	review, err := ParseReviewContent(data)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(review.ID) == "" {
		review.ID = id
	}
	return review, nil
}

// MutateReviewAtomic 在用户级互斥锁下执行 读取 -> 修改 -> 原子落盘
func (s *ReviewStore) MutateReviewAtomic(email, id string, mutateFn func(*Review) error) (*Review, error) {
	safeEmail, err := SanitizeEmail(email)
	if err != nil {
		return nil, err
	}
	targetPath, err := s.GetReviewFilePath(safeEmail, id)
	if err != nil {
		return nil, err
	}

	mu := s.getUserLock(safeEmail)
	mu.Lock()
	defer mu.Unlock()

	data, err := os.ReadFile(targetPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrReviewNotFound
		}
		return nil, err
	}

	review, err := ParseReviewContent(data)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(review.ID) == "" {
		review.ID = id
	}

	if err := mutateFn(review); err != nil {
		return nil, err
	}
	review.ID = id

	if err := s.writeReviewAtomicUnderLock(targetPath, review); err != nil {
		return nil, err
	}
	return review, nil
}

// ListReviews 列出指定用户的全部复盘记录（按 CreatedAt 降序排列）
func (s *ReviewStore) ListReviews(email string) ([]*Review, error) {
	safeEmail, err := SanitizeEmail(email)
	if err != nil {
		return nil, err
	}
	reviewsDir, err := s.GetUserReviewsDir(safeEmail)
	if err != nil {
		return nil, err
	}

	mu := s.getUserLock(safeEmail)
	mu.Lock()
	defer mu.Unlock()

	if _, err := os.Stat(reviewsDir); os.IsNotExist(err) {
		return []*Review{}, nil
	}

	entries, err := os.ReadDir(reviewsDir)
	if err != nil {
		return nil, err
	}

	reviews := make([]*Review, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		reviewID := strings.TrimSuffix(entry.Name(), ".md")
		if err := ValidateReviewID(reviewID); err != nil {
			continue
		}
		filePath := filepath.Join(reviewsDir, entry.Name())
		data, err := os.ReadFile(filePath)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			log.Printf("[ReviewStore] 读取复盘文件 %s 失败: %v", reviewID, err)
			continue
		}
		review, err := ParseReviewContent(data)
		if err != nil {
			log.Printf("[ReviewStore] 解析复盘文件 %s 失败: %v", reviewID, err)
			continue
		}
		if strings.TrimSpace(review.ID) == "" {
			review.ID = reviewID
		}
		reviews = append(reviews, review)
	}

	sort.Slice(reviews, func(i, j int) bool {
		ti, oki := ParseTimestampFlexible(reviews[i].CreatedAt, time.UTC)
		tj, okj := ParseTimestampFlexible(reviews[j].CreatedAt, time.UTC)
		if oki && okj && !ti.Equal(tj) {
			return ti.After(tj)
		}
		if reviews[i].CreatedAt != reviews[j].CreatedAt {
			return reviews[i].CreatedAt > reviews[j].CreatedAt
		}
		return reviews[i].ID > reviews[j].ID
	})

	return reviews, nil
}

// DeleteReview 删除单条复盘记录
func (s *ReviewStore) DeleteReview(email, id string) error {
	safeEmail, err := SanitizeEmail(email)
	if err != nil {
		return err
	}
	targetPath, err := s.GetReviewFilePath(safeEmail, id)
	if err != nil {
		return err
	}

	mu := s.getUserLock(safeEmail)
	mu.Lock()
	defer mu.Unlock()

	if err := os.Remove(targetPath); err != nil {
		if os.IsNotExist(err) {
			return ErrReviewNotFound
		}
		return err
	}
	return nil
}

// ParseReviewContent 将 Markdown + YAML FrontMatter 解析为 Review 对象
func ParseReviewContent(data []byte) (*Review, error) {
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	if !strings.HasPrefix(content, "---\n") {
		return nil, fmt.Errorf("非法复盘格式: 缺少 YAML FrontMatter 起始标记")
	}

	rest := content[4:]
	var yamlStr, bodyStr string
	switch {
	case strings.HasPrefix(rest, "---\n"):
		yamlStr = ""
		bodyStr = strings.TrimSpace(rest[4:])
	case rest == "---":
		yamlStr = ""
		bodyStr = ""
	default:
		if idx := strings.Index(rest, "\n---\n"); idx != -1 {
			yamlStr = rest[:idx]
			bodyStr = strings.TrimSpace(rest[idx+5:])
		} else if strings.HasSuffix(rest, "\n---") {
			yamlStr = rest[:len(rest)-4]
			bodyStr = ""
		} else {
			return nil, fmt.Errorf("非法复盘格式: 缺少 YAML FrontMatter 结束标记")
		}
	}

	var review Review
	if err := yaml.Unmarshal([]byte(yamlStr), &review.ReviewFrontMatter); err != nil {
		return nil, fmt.Errorf("解析复盘 FrontMatter YAML 失败: %w", err)
	}
	review.Content = bodyStr
	return &review, nil
}
