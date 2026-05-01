package server

import (
	"context"
	"notes_utility/internal/model"
	"notes_utility/internal/storage"
	notespb "notes_utility/proto"
	"time"
)

type Handler struct {
	notespb.UnimplementedNotesServiceServer
	st storage.Storage
}

func NewHandler(st storage.Storage) *Handler {
	return &Handler{st: st}
}

func (h *Handler) Add(ctx context.Context, req *notespb.AddRequest) (*notespb.AddResponse, error) {
	note := &model.Note{
		Title:     req.Title,
		Tag:       req.Tag,
		CreatedAt: time.Now().Unix(),
	}

	id, err := h.st.Add(note)
	if err != nil {
		return nil, err
	}

	return &notespb.AddResponse{Id: id}, nil
}

func (h *Handler) List(ctx context.Context, req *notespb.ListRequest) (*notespb.ListResponse, error) {
	items, err := h.st.List(req.Tag)
	if err != nil {
		return nil, err
	}

	var notes []*notespb.Note

	for _, n := range items {
		notes = append(notes, &notespb.Note{
			Id:        n.ID,
			Title:     n.Title,
			Tag:       n.Tag,
			CreatedAt: n.CreatedAt,
			RemindAt:  n.RemindAt,
		})
	}

	return &notespb.ListResponse{Notes: notes}, nil
}

func (h *Handler) Delete(ctx context.Context, req *notespb.DeleteRequest) (*notespb.DeleteResponse, error) {
	err := h.st.Delete(req.Id)
	if err != nil {
		return &notespb.DeleteResponse{Success: false}, err
	}

	return &notespb.DeleteResponse{Success: true}, nil
}

func (h *Handler) SetReminder(ctx context.Context, req *notespb.ReminderRequest) (*notespb.ReminderResponse, error) {
	remindAt := time.Now().Add(time.Hour).Unix()

	err := h.st.UpdateReminder(req.Id, remindAt)
	if err != nil {
		return &notespb.ReminderResponse{Set: false}, err
	}

	return &notespb.ReminderResponse{Set: true}, nil
}

func (h *Handler) Stats(ctx context.Context, req *notespb.StatsRequest) (*notespb.StatsResponse, error) {
	report, err := h.st.Stats(req.Period)
	if err != nil {
		return nil, err
	}

	return &notespb.StatsResponse{Report: report}, nil
}