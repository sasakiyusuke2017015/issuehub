package api

import (
	"net/http"
	"slices"

	"issuehub/internal/store"
)

// 改訂の候補 (P-0005) の口。

func (s *server) proposals(w http.ResponseWriter, req *http.Request) error {
	pg, err := page(req)
	if err != nil {
		return err
	}
	q, err := query(req)
	if err != nil {
		return err
	}
	list, err := s.store.ListProposals(req.Context(), req.PathValue("project"), store.ProposalFilter{Tool: q.Get("tool"), State: q.Get("state")}, pg)
	if err != nil {
		return err
	}
	writeJSON(w, 200, list)
	return nil
}

func (s *server) proposal(w http.ResponseWriter, req *http.Request) error {
	n, err := numberOf(req, "改訂の候補")
	if err != nil {
		return err
	}
	doc, err := s.store.GetProposal(req.Context(), req.PathValue("project"), n)
	if err != nil {
		return err
	}
	writeJSON(w, 200, doc)
	return nil
}

func (s *server) createProposals(w http.ResponseWriter, req *http.Request) error {
	meta, body, err := s.readWrite(req)
	if err != nil {
		return err
	}
	var in store.ProposalsInput
	if err := decodeStrict(body, &in); err != nil {
		return err
	}
	if err := refuseNull(body); err != nil {
		return err
	}
	res, err := s.store.CreateProposals(req.Context(), req.PathValue("project"), meta, in)
	if err != nil {
		return err
	}
	writeResult(w, res)
	return nil
}

func (s *server) proposalOp(w http.ResponseWriter, req *http.Request) error {
	meta, body, err := s.readWrite(req)
	if err != nil {
		return err
	}
	op := req.PathValue("op")
	if !slices.Contains(store.ProposalOps, op) {
		return &store.Error{Status: 404, Code: "not_found", Message: "操作が無い: " + op}
	}
	n, err := numberOf(req, "改訂の候補")
	if err != nil {
		return err
	}
	var in store.ProposalOpInput
	if err := decodeStrict(body, &in); err != nil {
		return err
	}
	if err := refuseNull(body); err != nil {
		return err
	}
	// 読んで捨てると、送った文書が効いたと誤って読める
	if op != "proposal-update" && in.Body != nil {
		return badRequest("%s は欄 body を使わない", op)
	}
	res, err := s.store.ProposalOp(req.Context(), req.PathValue("project"), n, op, meta, in)
	if err != nil {
		return err
	}
	writeResult(w, res)
	return nil
}
