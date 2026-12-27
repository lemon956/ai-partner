package companion

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

type examTask struct {
	Requests  int    `json:"requests"`
	Stage     string `json:"stage,omitempty"`
	Model     string `json:"model,omitempty"`
	Mode      string `json:"mode"`
	ID        string `json:"id"`
	Suite     string `json:"suite"`
	Section   string `json:"section"`
	Completed int    `json:"completed"`
	Planned   int    `json:"planned"`
	Status    string `json:"status"`
	Error     string `json:"error,omitempty"`
	cancel    context.CancelFunc
}

func (s *Server) listExams(w http.ResponseWriter, r *http.Request) error {
	s.mu.Lock()
	var task *examTask
	if s.exam != nil {
		snapshot := *s.exam
		task = &snapshot
	}
	s.mu.Unlock()
	if r.URL.Query().Get("progress") == "1" {
		writeJSON(w, 200, task)
		return nil
	}
	rows, err := s.Store.db.QueryContext(r.Context(), "SELECT summary FROM memory_exam_reports ORDER BY started DESC")
	if err != nil {
		return err
	}
	defer rows.Close()
	history := []json.RawMessage{}
	for rows.Next() {
		var raw []byte
		if err = rows.Scan(&raw); err != nil {
			return err
		}
		history = append(history, raw)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	writeJSON(w, 200, map[string]any{"task": task, "history": history, "sections": examSections, "protocol": examProtocol})
	return nil
}

func (s *Server) getExam(w http.ResponseWriter, r *http.Request) error {
	var raw []byte
	err := s.Store.db.QueryRowContext(r.Context(), "SELECT report FROM memory_exam_reports WHERE id=$1", r.PathValue("id")).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return httpError{404, "报告不存在或已过期"}
	}
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(raw)
	return err
}
func (s *Server) cancelExam(w http.ResponseWriter, r *http.Request) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.exam == nil || s.exam.ID != r.PathValue("id") || s.exam.cancel == nil {
		return httpError{409, "这次评测已结束"}
	}
	s.exam.cancel()
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// 创建评测任务与运行参数快照，页面可通过任务标识查询进度或取消。
func (s *Server) startExam(w http.ResponseWriter, r *http.Request) error {
	var input examInput
	if err := readInput(w, r, &input); err != nil {
		return err
	}
	run, err := s.prepareExam(r.Context(), input, false)
	if err != nil {
		return err
	}
	if !s.labMu.TryLock() {
		return httpError{409, "已有记忆评测在运行，请稍后重试"}
	}
	handedOff := false
	defer func() {
		if !handedOff {
			s.labMu.Unlock()
		}
	}()
	job := examTask{ID: identifier(), Suite: run.input.Suite, Status: "running", Planned: run.estimate.Count, Mode: run.input.Mode}
	// Continue on tab close, but honour cancellation and server shutdown.
	s.mu.Lock()
	if s.closing {
		s.mu.Unlock()
		return httpError{503, "服务正在关闭"}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Hour)
	job.cancel = cancel
	s.exam = &job
	snapshot := job
	s.turns.Add(1)
	s.mu.Unlock()
	handedOff = true
	go s.executeExam(ctx, &job, run)
	writeJSON(w, http.StatusAccepted, snapshot)
	return nil
}

// 在请求之外执行题集，统一管理运行结束、失败和取消时的报告状态。
func (s *Server) executeExam(ctx context.Context, job *examTask, run *examRun) {
	defer s.turns.Done()
	defer s.labMu.Unlock()
	defer job.cancel()
	saved := false
	defer func() {
		if recover() != nil {
			slog.Error("memory exam interrupted")
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		job.cancel = nil
		switch {
		case saved:
			job.Status = "done"
		case errors.Is(ctx.Err(), context.Canceled):
			job.Status = "cancelled"
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			job.Status = "failed"
			job.Error = "评测超时，可按单个题库重试。"
		default:
			job.Status = "failed"
			job.Error = "评测未完成，请检查数据库连接与迁移状态。"
		}
	}()
	in, cfg := run.request, run.config
	f := examFile{Summary: examSummary{ID: job.ID, Suite: job.Suite, Protocol: examProtocol, Started: time.Now().UTC(), Build: examBuild()}}
	f.Summary.Mode = run.input.Mode
	f.Summary.Signature = run.signature
	f.Estimate = &run.estimate
	f.Stats = &in.exam.Stats
	// 进度轮询只读锁内复制的标量，不与计费用的 map 并发读写。
	in.exam.onRequest = func(n int, stage, model string) {
		s.mu.Lock()
		job.Requests, job.Stage, job.Model = n, stage, model
		s.mu.Unlock()
	}
	f.Limit = run.input.Limit
	f.Budget = run.input.Budget
	digest := sha256.New()
	done := 0
	for _, p := range run.plans {
		if ctx.Err() != nil {
			return
		}
		fmt.Fprintln(digest, p.Section.ID, p.Hash)
		s.mu.Lock()
		job.Section = p.Section.Name
		job.Stage, job.Model = "", ""
		s.mu.Unlock()
		report := s.runBenchmarkCases(ctx, cfg, in, p.Cases, func(n int) {
			s.mu.Lock()
			job.Completed = done + n
			s.mu.Unlock()
		})
		if ctx.Err() != nil {
			return
		}
		report.Suite = p.Section.ID
		report.Protocol = examProtocol + "-" + p.Section.ID
		report.Hash = p.Hash
		f.Sections = append(f.Sections, report)
		done += report.Totals.Completed
		if in.exam.Stats.Stopped != "" {
			break
		}
	}
	f.Summary.Hash = fmt.Sprintf("%x", digest.Sum(nil))
	f.Summary.Duration = time.Since(f.Summary.Started).Milliseconds()
	f.summarize()
	f.Summary.Totals.Planned = job.Planned
	f.Summary.Complete = f.Summary.Complete && done == job.Planned
	if f.Stats != nil && f.Stats.Stopped != "" {
		f.Summary.Complete = false
	}
	if err := s.Store.saveExam(ctx, &f); err != nil {
		if ctx.Err() == nil {
			slog.Error("could not store memory evaluation")
		}
		return
	}
	saved = true
}
