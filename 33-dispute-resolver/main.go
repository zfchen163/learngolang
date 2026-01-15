package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
)

/*
分歧终端机系统
生产级示例：解决双方分歧的投票系统

功能：
1. 创建分歧议题
2. 双方提交方案
3. 第三方投票
4. 自动裁决
5. 历史记录

数据库表：
- disputes (分歧表)
- proposals (方案表)
- votes (投票表)
*/

// Dispute 分歧模型
type Dispute struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	PartyA      string `json:"party_a"`
	PartyB      string `json:"party_b"`
	Status      string `json:"status"` // pending, voting, resolved
	Winner      string `json:"winner"`
	CreatedAt   string `json:"created_at"`
}

// Proposal 方案模型
type Proposal struct {
	ID        int    `json:"id"`
	DisputeID int    `json:"dispute_id"`
	Party     string `json:"party"` // A or B
	Content   string `json:"content"`
	Votes     int    `json:"votes"`
}

// Vote 投票模型
type Vote struct {
	ID         int    `json:"id"`
	DisputeID  int    `json:"dispute_id"`
	Voter      string `json:"voter"`
	ProposalID int    `json:"proposal_id"`
	CreatedAt  string `json:"created_at"`
}

// Service 服务层
type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// CreateDispute 创建分歧
func (s *Service) CreateDispute(d *Dispute) error {
	query := `INSERT INTO disputes (title, description, party_a, party_b, status) 
			  VALUES (?, ?, ?, ?, 'pending')`
	result, err := s.db.Exec(query, d.Title, d.Description, d.PartyA, d.PartyB)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	d.ID = int(id)
	return nil
}

// SubmitProposal 提交方案
func (s *Service) SubmitProposal(p *Proposal) error {
	query := `INSERT INTO proposals (dispute_id, party, content) VALUES (?, ?, ?)`
	result, err := s.db.Exec(query, p.DisputeID, p.Party, p.Content)
	if err != nil {
		return err
	}
	id, _ := result.LastInsertId()
	p.ID = int(id)
	
	// 更新分歧状态
	s.db.Exec("UPDATE disputes SET status='voting' WHERE id=?", p.DisputeID)
	return nil
}

// VoteProposal 投票
func (s *Service) VoteProposal(disputeID int, voter string, proposalID int) error {
	// 检查是否已投票
	var count int
	s.db.QueryRow("SELECT COUNT(*) FROM votes WHERE dispute_id=? AND voter=?", disputeID, voter).Scan(&count)
	if count > 0 {
		return fmt.Errorf("您已经投过票了")
	}

	// 插入投票
	query := `INSERT INTO votes (dispute_id, voter, proposal_id) VALUES (?, ?, ?)`
	_, err := s.db.Exec(query, disputeID, voter, proposalID)
	if err != nil {
		return err
	}

	// 更新方案票数
	s.db.Exec("UPDATE proposals SET votes = votes + 1 WHERE id=?", proposalID)

	// 检查是否可以裁决
	s.checkAndResolve(disputeID)
	return nil
}

// checkAndResolve 检查并裁决
func (s *Service) checkAndResolve(disputeID int) {
	// 获取两个方案的票数
	var votesA, votesB int
	s.db.QueryRow("SELECT COALESCE(SUM(votes), 0) FROM proposals WHERE dispute_id=? AND party='A'", disputeID).Scan(&votesA)
	s.db.QueryRow("SELECT COALESCE(SUM(votes), 0) FROM proposals WHERE dispute_id=? AND party='B'", disputeID).Scan(&votesB)

	// 获取总投票数
	var totalVotes int
	s.db.QueryRow("SELECT COUNT(*) FROM votes WHERE dispute_id=?", disputeID).Scan(&totalVotes)

	// 如果投票数达到阈值（例如10票）或一方明显领先
	if totalVotes >= 10 || (votesA > votesB+5) || (votesB > votesA+5) {
		winner := "A"
		if votesB > votesA {
			winner = "B"
		} else if votesA == votesB {
			winner = "Tie"
		}

		s.db.Exec("UPDATE disputes SET status='resolved', winner=? WHERE id=?", winner, disputeID)
	}
}

// ListDisputes 列出分歧
func (s *Service) ListDisputes() ([]Dispute, error) {
	rows, err := s.db.Query("SELECT id, title, description, party_a, party_b, status, winner, created_at FROM disputes ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var disputes []Dispute
	for rows.Next() {
		var d Dispute
		rows.Scan(&d.ID, &d.Title, &d.Description, &d.PartyA, &d.PartyB, &d.Status, &d.Winner, &d.CreatedAt)
		disputes = append(disputes, d)
	}
	return disputes, nil
}

// GetDisputeDetails 获取分歧详情
func (s *Service) GetDisputeDetails(id int) (*Dispute, []Proposal, error) {
	var d Dispute
	err := s.db.QueryRow("SELECT id, title, description, party_a, party_b, status, winner, created_at FROM disputes WHERE id=?", id).
		Scan(&d.ID, &d.Title, &d.Description, &d.PartyA, &d.PartyB, &d.Status, &d.Winner, &d.CreatedAt)
	if err != nil {
		return nil, nil, err
	}

	rows, err := s.db.Query("SELECT id, dispute_id, party, content, votes FROM proposals WHERE dispute_id=?", id)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var proposals []Proposal
	for rows.Next() {
		var p Proposal
		rows.Scan(&p.ID, &p.DisputeID, &p.Party, &p.Content, &p.Votes)
		proposals = append(proposals, p)
	}

	return &d, proposals, nil
}

func initDatabase(db *sql.DB) error {
	sqls := []string{
		`CREATE TABLE IF NOT EXISTS disputes (
			id INT AUTO_INCREMENT PRIMARY KEY,
			title VARCHAR(200) NOT NULL,
			description TEXT,
			party_a VARCHAR(100) NOT NULL,
			party_b VARCHAR(100) NOT NULL,
			status ENUM('pending', 'voting', 'resolved') DEFAULT 'pending',
			winner VARCHAR(10),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS proposals (
			id INT AUTO_INCREMENT PRIMARY KEY,
			dispute_id INT NOT NULL,
			party ENUM('A', 'B') NOT NULL,
			content TEXT NOT NULL,
			votes INT DEFAULT 0,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (dispute_id) REFERENCES disputes(id)
		)`,
		`CREATE TABLE IF NOT EXISTS votes (
			id INT AUTO_INCREMENT PRIMARY KEY,
			dispute_id INT NOT NULL,
			voter VARCHAR(100) NOT NULL,
			proposal_id INT NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE KEY unique_vote (dispute_id, voter),
			FOREIGN KEY (dispute_id) REFERENCES disputes(id),
			FOREIGN KEY (proposal_id) REFERENCES proposals(id)
		)`,
	}

	for _, sql := range sqls {
		if _, err := db.Exec(sql); err != nil {
			return err
		}
	}
	return nil
}

// WebHandler Web处理器
type WebHandler struct {
	service *Service
	tmpl    *template.Template
}

func NewWebHandler(service *Service) (*WebHandler, error) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		return nil, err
	}
	return &WebHandler{service: service, tmpl: tmpl}, nil
}

func (h *WebHandler) IndexPage(w http.ResponseWriter, r *http.Request) {
	h.tmpl.Execute(w, nil)
}

// APIHandler API处理器
type APIHandler struct {
	service *Service
}

func NewAPIHandler(service *Service) *APIHandler {
	return &APIHandler{service: service}
}

func (h *APIHandler) CreateDisputeAPI(w http.ResponseWriter, r *http.Request) {
	d := &Dispute{
		Title:       r.FormValue("title"),
		Description: r.FormValue("description"),
		PartyA:      r.FormValue("party_a"),
		PartyB:      r.FormValue("party_b"),
	}

	if err := h.service.CreateDispute(d); err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "data": d})
}

func (h *APIHandler) SubmitProposalAPI(w http.ResponseWriter, r *http.Request) {
	disputeID, _ := strconv.Atoi(r.FormValue("dispute_id"))
	p := &Proposal{
		DisputeID: disputeID,
		Party:     r.FormValue("party"),
		Content:   r.FormValue("content"),
	}

	if err := h.service.SubmitProposal(p); err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "data": p})
}

func (h *APIHandler) VoteAPI(w http.ResponseWriter, r *http.Request) {
	disputeID, _ := strconv.Atoi(r.FormValue("dispute_id"))
	voter := r.FormValue("voter")
	proposalID, _ := strconv.Atoi(r.FormValue("proposal_id"))

	if err := h.service.VoteProposal(disputeID, voter, proposalID); err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}

func (h *APIHandler) ListDisputesAPI(w http.ResponseWriter, r *http.Request) {
	disputes, err := h.service.ListDisputes()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "data": disputes})
}

func (h *APIHandler) GetDisputeAPI(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])

	dispute, proposals, err := h.service.GetDisputeDetails(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"dispute":    dispute,
		"proposals":  proposals,
	})
}

func main() {
	dsn := "root:password@tcp(localhost:3306)/dispute_resolver?charset=utf8mb4&parseTime=True"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	if err := initDatabase(db); err != nil {
		log.Fatal(err)
	}

	service := NewService(db)
	webHandler, _ := NewWebHandler(service)
	apiHandler := NewAPIHandler(service)

	r := mux.NewRouter()
	r.HandleFunc("/", webHandler.IndexPage)
	r.HandleFunc("/api/disputes", apiHandler.ListDisputesAPI).Methods("GET")
	r.HandleFunc("/api/disputes", apiHandler.CreateDisputeAPI).Methods("POST")
	r.HandleFunc("/api/disputes/{id:[0-9]+}", apiHandler.GetDisputeAPI).Methods("GET")
	r.HandleFunc("/api/proposals", apiHandler.SubmitProposalAPI).Methods("POST")
	r.HandleFunc("/api/votes", apiHandler.VoteAPI).Methods("POST")

	fmt.Println("服务器启动在 http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

/*
测试方法：
1. 启动 MySQL
2. go run main.go
3. 访问 http://localhost:8080
4. 创建分歧 -> 提交方案 -> 投票 -> 自动裁决

安装依赖：
go get github.com/go-sql-driver/mysql
go get github.com/gorilla/mux
*/
