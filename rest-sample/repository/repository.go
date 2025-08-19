package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type SqlConfig struct {
	Host         string
	Port         int
	DatabaseName string
	User         string
	Password     string
	CaPath       string
}

// MysqlRepository DB 연결과 장애 복구를 관리하는 Repository
type MysqlRepository struct {
	reader       *sql.DB
	writer       *sql.DB
	readerConfig *SqlConfig
	writerConfig *SqlConfig
}

var repository *MysqlRepository

// NewMysqlRepository 새로운 MySQL Repository 생성
func NewMysqlRepository(readerConfig *SqlConfig, writerConfig *SqlConfig) *MysqlRepository {
	repo := &MysqlRepository{
		readerConfig: readerConfig,
		writerConfig: writerConfig,
	}

	// 초기 연결 설정
	if err := repo.initReaderConnection(); err != nil {
		log.Fatalf("Failed to establish initial reader connection: %v", err)
	}

	if err := repo.initWriterConnection(); err != nil {
		log.Fatalf("Failed to establish initial writer connection: %v", err)
	}

	repository = repo
	return repo
}

// initReaderConnection Reader 데이터베이스 연결 초기화
func (m *MysqlRepository) initReaderConnection() error {
	endpoint := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&timeout=5s&readTimeout=30s&writeTimeout=30s",
		m.readerConfig.User, m.readerConfig.Password,
		m.readerConfig.Host, m.readerConfig.Port,
		m.readerConfig.DatabaseName)

	reader, err := sql.Open("mysql", endpoint)
	if err != nil {
		return err
	}

	// 연결 풀 설정
	reader.SetMaxOpenConns(30)
	reader.SetMaxIdleConns(30)
	reader.SetConnMaxLifetime(time.Minute)

	// 연결 테스트
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := reader.PingContext(ctx); err != nil {
		reader.Close()
		return fmt.Errorf("reader connection test failed: %w", err)
	}

	// 기존 연결이 있으면 닫기
	if m.reader != nil {
		m.reader.Close()
	}

	m.reader = reader
	return nil
}

// initWriterConnection Writer 데이터베이스 연결 초기화
func (m *MysqlRepository) initWriterConnection() error {
	endpoint := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&timeout=5s&readTimeout=30s&writeTimeout=30s",
		m.writerConfig.User, m.writerConfig.Password,
		m.writerConfig.Host, m.writerConfig.Port,
		m.writerConfig.DatabaseName)

	writer, err := sql.Open("mysql", endpoint)
	if err != nil {
		return err
	}

	// 연결 풀 설정
	writer.SetMaxOpenConns(30)
	writer.SetMaxIdleConns(30)
	writer.SetConnMaxLifetime(time.Minute * 3)

	// 연결 테스트 및 Writer 인스턴스 확인
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := writer.PingContext(ctx); err != nil {
		writer.Close()
		return fmt.Errorf("reader connection test failed: %w", err)
	}

	// 기존 연결이 있으면 닫기
	if m.writer != nil {
		m.writer.Close()
	}

	m.writer = writer
	return nil
}
