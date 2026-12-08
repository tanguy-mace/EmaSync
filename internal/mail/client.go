package mail

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	netmail "net/mail"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	gomessage "github.com/emersion/go-message"
	_ "github.com/emersion/go-message/charset"
	gomail "github.com/emersion/go-message/mail"
	"github.com/microcosm-cc/bluemonday"
	"golang.org/x/text/encoding/ianaindex"
	"golang.org/x/text/transform"
)

const IMAPAddr = "imap.etu.mines-ales.fr:993"

type Address struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Folder struct {
	Name   string `json:"name"`
	Label  string `json:"label"`
	Total  uint32 `json:"total"`
	Unread uint32 `json:"unread"`
}

type AttachmentMeta struct {
	Index       int    `json:"index"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int    `json:"size"`
}

type MessageSummary struct {
	UID            uint32    `json:"uid"`
	Folder         string    `json:"folder"`
	Subject        string    `json:"subject"`
	From           []Address `json:"from"`
	To             []Address `json:"to"`
	Date           time.Time `json:"date"`
	Read           bool      `json:"read"`
	Flagged        bool      `json:"flagged"`
	HasAttachments bool      `json:"has_attachments"`
	Snippet        string    `json:"snippet"`
	Size           int64     `json:"size"`
}

type MessageDetail struct {
	MessageSummary
	CC          []Address        `json:"cc,omitempty"`
	TextBody    string           `json:"text_body"`
	HTMLBody    string           `json:"html_body"`
	Attachments []AttachmentMeta `json:"attachments"`
}

type AttachmentData struct {
	Filename    string
	ContentType string
	Data        []byte
}

type ListResult struct {
	Folder      string           `json:"folder"`
	Messages    []MessageSummary `json:"messages"`
	LoadedCount int              `json:"loaded_count"`
	TotalCount  uint32           `json:"total_count"`
	HasMore     bool             `json:"has_more"`
}

type SearchParams struct {
	Folder         string
	Query          string
	From           string
	Subject        string
	UnreadOnly     bool
	FlaggedOnly    bool
	HasAttachments bool
	Days           int
	ServerSearch   bool
}

type Service struct {
	mu           sync.RWMutex
	user         string
	pass         string
	summaries    map[string]map[uint32]MessageSummary // folder -> uid -> summary
	folderTotals map[string]uint32
	details      map[string]MessageDetail // "folder:uid" -> detail
	sanitizer    *bluemonday.Policy
}

func NewService() *Service {
	p := bluemonday.UGCPolicy()
	p.AllowStyles("color", "background-color", "font-weight", "font-style", "text-decoration", "text-align", "margin", "margin-top", "margin-bottom", "margin-left", "margin-right", "padding", "border", "border-collapse", "width", "max-width", "font-size", "line-height").Globally()
	p.AllowAttrs("style", "class", "align", "valign", "width", "cellpadding", "cellspacing", "border", "colspan", "rowspan").Globally()
	p.AllowDataURIImages()
	p.AllowURLSchemes("http", "https", "mailto", "data")
	p.AddTargetBlankToFullyQualifiedLinks(true)

	return &Service{
		summaries:    make(map[string]map[uint32]MessageSummary),
		folderTotals: make(map[string]uint32),
		details:      make(map[string]MessageDetail),
		sanitizer:    p,
	}
}

func (s *Service) SetCredentials(localPart, password string) {
	s.mu.Lock()
	changed := s.user != localPart || s.pass != password
	s.user = localPart
	s.pass = password
	if changed {
		s.summaries = make(map[string]map[uint32]MessageSummary)
		s.folderTotals = make(map[string]uint32)
		s.details = make(map[string]MessageDetail)
	}
	s.mu.Unlock()
}

func (s *Service) Clear() {
	s.mu.Lock()
	s.user = ""
	s.pass = ""
	s.summaries = make(map[string]map[uint32]MessageSummary)
	s.folderTotals = make(map[string]uint32)
	s.details = make(map[string]MessageDetail)
	s.mu.Unlock()
}

func (s *Service) credentials() (string, string, error) {
	s.mu.RLock()
	u, p := s.user, s.pass
	s.mu.RUnlock()
	if u == "" || p == "" {
		return "", "", errors.New("non connecté au serveur mail")
	}
	return u, p, nil
}

func dialIMAP(user, pass string) (*imapclient.Client, error) {
	opts := &imapclient.Options{
		TLSConfig: &tls.Config{
			ServerName: "imap.etu.mines-ales.fr",
			MinVersion: tls.VersionTLS12,
		},
	}
	c, err := imapclient.DialTLS(IMAPAddr, opts)
	if err != nil {
		return nil, fmt.Errorf("connexion IMAPS échouée: %w", err)
	}
	if err := c.Login(user, pass).Wait(); err != nil {
		_ = c.Close()
		return nil, fmt.Errorf("identifiants mail incorrects: %w", err)
	}
	return c, nil
}

func (s *Service) VerifyLogin(localPart, password string) error {
	c, err := dialIMAP(localPart, password)
	if err != nil {
		return err
	}
	_ = c.Logout().Wait()
	_ = c.Close()
	return nil
}

func folderLabel(name string) string {
	switch strings.ToLower(name) {
	case "inbox":
		return "Boîte de réception"
	case "sent", "sent items", "sent messages":
		return "Envoyés"
	case "drafts":
		return "Brouillons"
	case "junk", "spam":
		return "Indésirables"
	case "trash", "deleted", "deleted items":
		return "Corbeille"
	default:
		return name
	}
}

func folderOrder(name string) int {
	switch strings.ToLower(name) {
	case "inbox":
		return 0
	case "sent":
		return 1
	case "drafts":
		return 2
	case "junk":
		return 3
	case "trash":
		return 4
	default:
		return 10
	}
}

func (s *Service) ListFolders() ([]Folder, error) {
	user, pass, err := s.credentials()
	if err != nil {
		return nil, err
	}
	c, err := dialIMAP(user, pass)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = c.Logout().Wait()
		_ = c.Close()
	}()

	mailboxes, err := c.List("", "*", &imap.ListOptions{
		ReturnStatus: &imap.StatusOptions{
			NumMessages: true,
			NumUnseen:   true,
		},
	}).Collect()
	if err != nil {
		return nil, err
	}

	out := make([]Folder, 0, len(mailboxes))
	for _, mb := range mailboxes {
		var total, unread uint32
		if mb.Status != nil {
			if mb.Status.NumMessages != nil {
				total = *mb.Status.NumMessages
			}
			if mb.Status.NumUnseen != nil {
				unread = *mb.Status.NumUnseen
			}
		}
		out = append(out, Folder{
			Name:   mb.Mailbox,
			Label:  folderLabel(mb.Mailbox),
			Total:  total,
			Unread: unread,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		oi, oj := folderOrder(out[i].Name), folderOrder(out[j].Name)
		if oi != oj {
			return oi < oj
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// ListMessages fetches messages [offset, offset+limit) newest-first, caching them
// so subsequent reads, instant filtering, and AI context access are zero-latency.
func (s *Service) ListMessages(folder string, offset, limit int, force bool) (*ListResult, error) {
	if folder == "" {
		folder = "INBOX"
	}
	if limit <= 0 {
		limit = 40
	}
	if limit > 200 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}

	if !force {
		s.mu.RLock()
		cachedMap := s.summaries[folder]
		totalCached := s.folderTotals[folder]
		s.mu.RUnlock()
		if len(cachedMap) >= offset+limit && totalCached > 0 {
			all := s.sortedCached(folder)
			return &ListResult{
				Folder:      folder,
				Messages:    all,
				LoadedCount: len(all),
				TotalCount:  totalCached,
				HasMore:     uint32(len(all)) < totalCached,
			}, nil
		}
	}

	user, pass, err := s.credentials()
	if err != nil {
		return nil, err
	}
	c, err := dialIMAP(user, pass)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = c.Logout().Wait()
		_ = c.Close()
	}()

	sel, err := c.Select(folder, &imap.SelectOptions{ReadOnly: true}).Wait()
	if err != nil {
		return nil, fmt.Errorf("ouverture dossier %s échouée: %w", folder, err)
	}

	total := sel.NumMessages
	if total == 0 {
		s.mu.Lock()
		s.folderTotals[folder] = 0
		if force {
			s.summaries[folder] = make(map[uint32]MessageSummary)
		}
		s.mu.Unlock()
		return &ListResult{
			Folder:      folder,
			Messages:    []MessageSummary{},
			LoadedCount: 0,
			TotalCount:  0,
			HasMore:     false,
		}, nil
	}

	endSeq := int(total) - offset
	if endSeq < 1 {
		all := s.sortedCached(folder)
		return &ListResult{
			Folder:      folder,
			Messages:    all,
			LoadedCount: len(all),
			TotalCount:  total,
			HasMore:     false,
		}, nil
	}
	startSeq := endSeq - limit + 1
	if startSeq < 1 {
		startSeq = 1
	}

	var seqSet imap.SeqSet
	seqSet.AddRange(uint32(startSeq), uint32(endSeq))

	fetched, err := fetchSummaries(c, folder, seqSet)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	if force && offset == 0 {
		s.summaries[folder] = make(map[uint32]MessageSummary)
	}
	if s.summaries[folder] == nil {
		s.summaries[folder] = make(map[uint32]MessageSummary)
	}
	for _, msg := range fetched {
		s.summaries[folder][msg.UID] = msg
	}
	s.folderTotals[folder] = total
	s.mu.Unlock()

	all := s.sortedCached(folder)
	return &ListResult{
		Folder:      folder,
		Messages:    all,
		LoadedCount: len(all),
		TotalCount:  total,
		HasMore:     uint32(len(all)) < total,
	}, nil
}

func fetchSummaries(c *imapclient.Client, folder string, numSet imap.NumSet) ([]MessageSummary, error) {
	bodySnippet := &imap.FetchItemBodySection{
		Specifier: imap.PartSpecifierText,
		Peek:      true,
		Partial:   &imap.SectionPartial{Offset: 0, Size: 512},
	}
	opts := &imap.FetchOptions{
		UID:           true,
		Flags:         true,
		Envelope:      true,
		InternalDate:  true,
		RFC822Size:    true,
		BodyStructure: &imap.FetchItemBodyStructure{Extended: true},
		BodySection:   []*imap.FetchItemBodySection{bodySnippet},
	}

	msgs, err := c.Fetch(numSet, opts).Collect()
	if err != nil {
		return nil, err
	}

	out := make([]MessageSummary, 0, len(msgs))
	for _, m := range msgs {
		sum := convertSummary(folder, m)
		out = append(out, sum)
	}
	return out, nil
}

func convertSummary(folder string, m *imapclient.FetchMessageBuffer) MessageSummary {
	sum := MessageSummary{
		UID:    uint32(m.UID),
		Folder: folder,
		Date:   m.InternalDate,
		Size:   m.RFC822Size,
	}
	for _, fl := range m.Flags {
		if fl == imap.FlagSeen {
			sum.Read = true
		}
		if fl == imap.FlagFlagged {
			sum.Flagged = true
		}
	}
	if m.Envelope != nil {
		sum.Subject = decodeHeader(m.Envelope.Subject)
		if sum.Subject == "" {
			sum.Subject = "(Sans objet)"
		}
		if !m.Envelope.Date.IsZero() {
			sum.Date = m.Envelope.Date
		}
		for _, a := range m.Envelope.From {
			sum.From = append(sum.From, Address{
				Name:  decodeHeader(a.Name),
				Email: a.Addr(),
			})
		}
		for _, a := range m.Envelope.To {
			sum.To = append(sum.To, Address{
				Name:  decodeHeader(a.Name),
				Email: a.Addr(),
			})
		}
	}
	if m.BodyStructure != nil {
		sum.HasAttachments = hasAttachments(m.BodyStructure)
	}
	for _, bs := range m.BodySection {
		if len(bs.Bytes) > 0 {
			sum.Snippet = extractCleanSnippet(bs.Bytes)
			break
		}
	}
	return sum
}

func hasAttachments(bs imap.BodyStructure) bool {
	switch v := bs.(type) {
	case *imap.BodyStructureSinglePart:
		disp := v.Disposition()
		if disp != nil && strings.EqualFold(disp.Value, "attachment") {
			return true
		}
		if strings.EqualFold(v.Type, "application") && !strings.EqualFold(v.Subtype, "pgp-signature") && !strings.EqualFold(v.Subtype, "pkcs7-signature") {
			return true
		}
		return false
	case *imap.BodyStructureMultiPart:
		for _, child := range v.Children {
			if hasAttachments(child) {
				return true
			}
		}
		return false
	default:
		return false
	}
}

func extractCleanSnippet(raw []byte) string {
	s := string(raw)
	// Strip MIME boundary lines & base64 blobs if partial landed on multipart header
	lines := strings.Split(s, "\n")
	var kept []string
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		if strings.HasPrefix(t, "--") || strings.HasPrefix(strings.ToLower(t), "content-") || strings.HasPrefix(strings.ToLower(t), "charset=") || strings.HasPrefix(t, "<!DOCTYPE") || strings.HasPrefix(t, "<html") || strings.HasPrefix(t, "<style") {
			continue
		}
		// Skip lines that look like base64
		if len(t) > 50 && !strings.Contains(t, " ") {
			continue
		}
		kept = append(kept, t)
	}
	joined := strings.Join(kept, " ")
	joined = stripHTMLTags(joined)
	joined = strings.Join(strings.Fields(joined), " ")
	if len([]rune(joined)) > 160 {
		r := []rune(joined)
		joined = string(r[:160]) + "…"
	}
	return joined
}

func stripHTMLTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			b.WriteRune(' ')
			continue
		}
		if !inTag {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func decodeHeader(s string) string {
	if s == "" {
		return ""
	}
	dec := &mime.WordDecoder{
		CharsetReader: func(charset string, input io.Reader) (io.Reader, error) {
			enc, err := ianaindex.MIME.Encoding(charset)
			if err != nil || enc == nil {
				return input, nil
			}
			return transform.NewReader(input, enc.NewDecoder()), nil
		},
	}
	out, err := dec.DecodeHeader(s)
	if err != nil {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(out)
}

func (s *Service) sortedCached(folder string) []MessageSummary {
	s.mu.RLock()
	m := s.summaries[folder]
	out := make([]MessageSummary, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	s.mu.RUnlock()

	sort.Slice(out, func(i, j int) bool {
		if !out[i].Date.Equal(out[j].Date) {
			return out[i].Date.After(out[j].Date)
		}
		return out[i].UID > out[j].UID
	})
	return out
}

// LoadedMessages returns all currently loaded INBOX (or all folders) summaries for AI context.
func (s *Service) LoadedMessages(folder string) ([]MessageSummary, uint32) {
	if folder == "" {
		folder = "INBOX"
	}
	all := s.sortedCached(folder)
	s.mu.RLock()
	tot := s.folderTotals[folder]
	s.mu.RUnlock()
	return all, tot
}

func (s *Service) FindSummaryByUID(uid uint32) (MessageSummary, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, m := range s.summaries {
		if sum, ok := m[uid]; ok {
			return sum, true
		}
	}
	return MessageSummary{}, false
}

func (s *Service) GetMessage(folder string, uid uint32) (*MessageDetail, error) {
	if folder == "" {
		folder = "INBOX"
	}
	cacheKey := fmt.Sprintf("%s:%d", folder, uid)
	s.mu.RLock()
	if det, ok := s.details[cacheKey]; ok {
		if sum, ok2 := s.summaries[folder][uid]; ok2 {
			det.Read = sum.Read
			det.Flagged = sum.Flagged
		}
		s.mu.RUnlock()
		return &det, nil
	}
	s.mu.RUnlock()

	raw, flags, internalDate, size, err := s.fetchRawMessage(folder, uid)
	if err != nil {
		return nil, err
	}

	det, err := s.parseRawMessage(folder, uid, raw, flags, internalDate, size)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	s.details[cacheKey] = *det
	if s.summaries[folder] == nil {
		s.summaries[folder] = make(map[uint32]MessageSummary)
	}
	s.summaries[folder][uid] = det.MessageSummary
	s.mu.Unlock()

	return det, nil
}

func (s *Service) GetAttachment(folder string, uid uint32, index int) (*AttachmentData, error) {
	if folder == "" {
		folder = "INBOX"
	}
	raw, _, _, _, err := s.fetchRawMessage(folder, uid)
	if err != nil {
		return nil, err
	}

	mr, err := gomessage.Read(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	mailReader := gomail.NewReader(mr)
	idx := 0
	for {
		p, err := mailReader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			break
		}
		if ah, ok := p.Header.(*gomail.AttachmentHeader); ok {
			if idx == index {
				fn, _ := ah.Filename()
				if fn == "" {
					fn = fmt.Sprintf("piece-jointe-%d", idx+1)
				}
				ct, _, _ := ah.ContentType()
				data, err := io.ReadAll(p.Body)
				if err != nil {
					return nil, err
				}
				return &AttachmentData{
					Filename:    decodeHeader(fn),
					ContentType: ct,
					Data:        data,
				}, nil
			}
			idx++
		}
	}
	return nil, errors.New("pièce jointe introuvable")
}

func (s *Service) fetchRawMessage(folder string, uid uint32) ([]byte, []imap.Flag, time.Time, int64, error) {
	user, pass, err := s.credentials()
	if err != nil {
		return nil, nil, time.Time{}, 0, err
	}
	c, err := dialIMAP(user, pass)
	if err != nil {
		return nil, nil, time.Time{}, 0, err
	}
	defer func() {
		_ = c.Logout().Wait()
		_ = c.Close()
	}()

	if _, err := c.Select(folder, &imap.SelectOptions{ReadOnly: true}).Wait(); err != nil {
		return nil, nil, time.Time{}, 0, err
	}

	var uidSet imap.UIDSet
	uidSet.AddNum(imap.UID(uid))

	bodySec := &imap.FetchItemBodySection{Peek: true}
	msgs, err := c.Fetch(uidSet, &imap.FetchOptions{
		UID:          true,
		Flags:        true,
		InternalDate: true,
		RFC822Size:   true,
		BodySection:  []*imap.FetchItemBodySection{bodySec},
	}).Collect()
	if err != nil {
		return nil, nil, time.Time{}, 0, err
	}
	if len(msgs) == 0 {
		return nil, nil, time.Time{}, 0, errors.New("message introuvable")
	}
	m := msgs[0]
	var raw []byte
	for _, bs := range m.BodySection {
		if len(bs.Bytes) > 0 {
			raw = bs.Bytes
			break
		}
	}
	if len(raw) == 0 {
		return nil, nil, time.Time{}, 0, errors.New("corps du message vide")
	}
	return raw, m.Flags, m.InternalDate, m.RFC822Size, nil
}

func (s *Service) parseRawMessage(folder string, uid uint32, raw []byte, flags []imap.Flag, internalDate time.Time, size int64) (*MessageDetail, error) {
	det := &MessageDetail{
		MessageSummary: MessageSummary{
			UID:    uid,
			Folder: folder,
			Date:   internalDate,
			Size:   size,
		},
		Attachments: []AttachmentMeta{},
	}
	for _, fl := range flags {
		if fl == imap.FlagSeen {
			det.Read = true
		}
		if fl == imap.FlagFlagged {
			det.Flagged = true
		}
	}

	entity, err := gomessage.Read(bytes.NewReader(raw))
	if err != nil && !gomessage.IsUnknownCharset(err) {
		// Fallback plain
		det.TextBody = string(raw)
		return det, nil
	}
	mr := gomail.NewReader(entity)

	if subj, err := mr.Header.Subject(); err == nil {
		det.Subject = decodeHeader(subj)
	}
	if det.Subject == "" {
		det.Subject = "(Sans objet)"
	}
	if dt, err := mr.Header.Date(); err == nil && !dt.IsZero() {
		det.Date = dt
	}
	if froms, err := mr.Header.AddressList("From"); err == nil {
		for _, a := range froms {
			det.From = append(det.From, Address{Name: decodeHeader(a.Name), Email: a.Address})
		}
	}
	if tos, err := mr.Header.AddressList("To"); err == nil {
		for _, a := range tos {
			det.To = append(det.To, Address{Name: decodeHeader(a.Name), Email: a.Address})
		}
	}
	if ccs, err := mr.Header.AddressList("Cc"); err == nil {
		for _, a := range ccs {
			det.CC = append(det.CC, Address{Name: decodeHeader(a.Name), Email: a.Address})
		}
	}

	inlineCIDs := make(map[string]string)
	var textParts []string
	var htmlParts []string
	attIdx := 0

	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil && !gomessage.IsUnknownCharset(err) {
			break
		}
		if p == nil {
			break
		}
		switch h := p.Header.(type) {
		case *gomail.InlineHeader:
			ct, _, _ := h.ContentType()
			b, _ := io.ReadAll(io.LimitReader(p.Body, 4*1024*1024))
			cid := strings.Trim(h.Get("Content-ID"), "<> ")
			if strings.HasPrefix(strings.ToLower(ct), "image/") && cid != "" {
				inlineCIDs[cid] = fmt.Sprintf("data:%s;base64,%s", ct, base64.StdEncoding.EncodeToString(b))
				continue
			}
			switch strings.ToLower(ct) {
			case "text/plain":
				textParts = append(textParts, string(b))
			case "text/html":
				htmlParts = append(htmlParts, string(b))
			}
		case *gomail.AttachmentHeader:
			fn, _ := h.Filename()
			ct, _, _ := h.ContentType()
			b, _ := io.ReadAll(io.LimitReader(p.Body, 16*1024*1024))
			if fn == "" {
				fn = fmt.Sprintf("piece-jointe-%d", attIdx+1)
			}
			det.Attachments = append(det.Attachments, AttachmentMeta{
				Index:       attIdx,
				Filename:    decodeHeader(fn),
				ContentType: ct,
				Size:        len(b),
			})
			attIdx++
		}
	}

	// Fallback if single non-multipart message
	if len(textParts) == 0 && len(htmlParts) == 0 {
		if m, err := netmail.ReadMessage(bytes.NewReader(raw)); err == nil {
			b, _ := io.ReadAll(io.LimitReader(m.Body, 2*1024*1024))
			ct := strings.ToLower(m.Header.Get("Content-Type"))
			if strings.Contains(ct, "text/html") {
				htmlParts = append(htmlParts, string(b))
			} else {
				textParts = append(textParts, string(b))
			}
		}
	}

	det.TextBody = strings.TrimSpace(strings.Join(textParts, "\n\n"))
	if len(htmlParts) > 0 {
		rawHTML := strings.Join(htmlParts, "\n")
		for cid, dataURI := range inlineCIDs {
			rawHTML = strings.ReplaceAll(rawHTML, "cid:"+cid, dataURI)
		}
		det.HTMLBody = s.sanitizer.Sanitize(rawHTML)
	}
	if det.TextBody == "" && det.HTMLBody != "" {
		det.TextBody = strings.TrimSpace(strings.Join(strings.Fields(stripHTMLTags(det.HTMLBody)), " "))
	}
	det.HasAttachments = len(det.Attachments) > 0
	if det.TextBody != "" {
		r := []rune(strings.Join(strings.Fields(det.TextBody), " "))
		if len(r) > 160 {
			det.Snippet = string(r[:160]) + "…"
		} else {
			det.Snippet = string(r)
		}
	}
	return det, nil
}

func (s *Service) Search(params SearchParams) ([]MessageSummary, error) {
	if params.Folder == "" {
		params.Folder = "INBOX"
	}

	// Fast local filter over cached summaries first
	local := s.filterLocal(params)
	if !params.ServerSearch {
		return local, nil
	}

	// Server-side IMAP UID SEARCH to discover older emails beyond loaded page
	user, pass, err := s.credentials()
	if err != nil {
		return local, nil
	}
	c, err := dialIMAP(user, pass)
	if err != nil {
		return local, nil
	}
	defer func() {
		_ = c.Logout().Wait()
		_ = c.Close()
	}()

	if _, err := c.Select(params.Folder, &imap.SelectOptions{ReadOnly: true}).Wait(); err != nil {
		return local, nil
	}

	crit := &imap.SearchCriteria{}
	if params.Query != "" {
		crit.Text = []string{params.Query}
	}
	if params.From != "" {
		crit.Header = append(crit.Header, imap.SearchCriteriaHeaderField{Key: "From", Value: params.From})
	}
	if params.Subject != "" {
		crit.Header = append(crit.Header, imap.SearchCriteriaHeaderField{Key: "Subject", Value: params.Subject})
	}
	if params.UnreadOnly {
		crit.NotFlag = append(crit.NotFlag, imap.FlagSeen)
	}
	if params.FlaggedOnly {
		crit.Flag = append(crit.Flag, imap.FlagFlagged)
	}
	if params.Days > 0 {
		crit.Since = time.Now().AddDate(0, 0, -params.Days)
	}

	res, err := c.UIDSearch(crit, nil).Wait()
	if err != nil || len(res.AllUIDs()) == 0 {
		return local, nil
	}

	uids := res.AllUIDs()
	sort.Slice(uids, func(i, j int) bool { return uids[i] > uids[j] })
	if len(uids) > 60 {
		uids = uids[:60]
	}

	var missing imap.UIDSet
	s.mu.RLock()
	cached := s.summaries[params.Folder]
	for _, u := range uids {
		if _, ok := cached[uint32(u)]; !ok {
			missing.AddNum(u)
		}
	}
	s.mu.RUnlock()

	if len(missing) > 0 {
		fetched, err := fetchSummaries(c, params.Folder, missing)
		if err == nil {
			s.mu.Lock()
			if s.summaries[params.Folder] == nil {
				s.summaries[params.Folder] = make(map[uint32]MessageSummary)
			}
			for _, m := range fetched {
				s.summaries[params.Folder][m.UID] = m
			}
			s.mu.Unlock()
		}
	}

	out := make([]MessageSummary, 0, len(uids))
	s.mu.RLock()
	for _, u := range uids {
		if sum, ok := s.summaries[params.Folder][uint32(u)]; ok {
			if params.HasAttachments && !sum.HasAttachments {
				continue
			}
			out = append(out, sum)
		}
	}
	s.mu.RUnlock()

	sort.Slice(out, func(i, j int) bool {
		return out[i].Date.After(out[j].Date)
	})
	return out, nil
}

func (s *Service) filterLocal(p SearchParams) []MessageSummary {
	all := s.sortedCached(p.Folder)
	q := strings.ToLower(strings.TrimSpace(p.Query))
	fromQ := strings.ToLower(strings.TrimSpace(p.From))
	subjQ := strings.ToLower(strings.TrimSpace(p.Subject))
	var cutoff time.Time
	if p.Days > 0 {
		cutoff = time.Now().AddDate(0, 0, -p.Days)
	}

	out := make([]MessageSummary, 0, len(all))
	for _, m := range all {
		if p.UnreadOnly && m.Read {
			continue
		}
		if p.FlaggedOnly && !m.Flagged {
			continue
		}
		if p.HasAttachments && !m.HasAttachments {
			continue
		}
		if !cutoff.IsZero() && m.Date.Before(cutoff) {
			continue
		}
		if fromQ != "" && !matchAddresses(m.From, fromQ) {
			continue
		}
		if subjQ != "" && !strings.Contains(strings.ToLower(m.Subject), subjQ) {
			continue
		}
		if q != "" {
			if !strings.Contains(strings.ToLower(m.Subject), q) &&
				!strings.Contains(strings.ToLower(m.Snippet), q) &&
				!matchAddresses(m.From, q) &&
				!matchAddresses(m.To, q) {
				continue
			}
		}
		out = append(out, m)
	}
	return out
}

func matchAddresses(addrs []Address, needle string) bool {
	for _, a := range addrs {
		if strings.Contains(strings.ToLower(a.Name), needle) || strings.Contains(strings.ToLower(a.Email), needle) {
			return true
		}
	}
	return false
}

func (s *Service) SetFlags(folder string, uid uint32, read *bool, flagged *bool) error {
	if folder == "" {
		folder = "INBOX"
	}
	user, pass, err := s.credentials()
	if err != nil {
		return err
	}
	c, err := dialIMAP(user, pass)
	if err != nil {
		return err
	}
	defer func() {
		_ = c.Logout().Wait()
		_ = c.Close()
	}()

	if _, err := c.Select(folder, nil).Wait(); err != nil {
		return err
	}
	var uidSet imap.UIDSet
	uidSet.AddNum(imap.UID(uid))

	if read != nil {
		op := imap.StoreFlagsAdd
		if !*read {
			op = imap.StoreFlagsDel
		}
		if err := c.Store(uidSet, &imap.StoreFlags{Op: op, Silent: true, Flags: []imap.Flag{imap.FlagSeen}}, nil).Close(); err != nil {
			return err
		}
	}
	if flagged != nil {
		op := imap.StoreFlagsAdd
		if !*flagged {
			op = imap.StoreFlagsDel
		}
		if err := c.Store(uidSet, &imap.StoreFlags{Op: op, Silent: true, Flags: []imap.Flag{imap.FlagFlagged}}, nil).Close(); err != nil {
			return err
		}
	}

	s.mu.Lock()
	if m, ok := s.summaries[folder]; ok {
		if sum, ok2 := m[uid]; ok2 {
			if read != nil {
				sum.Read = *read
			}
			if flagged != nil {
				sum.Flagged = *flagged
			}
			m[uid] = sum
		}
	}
	key := fmt.Sprintf("%s:%d", folder, uid)
	if det, ok := s.details[key]; ok {
		if read != nil {
			det.Read = *read
		}
		if flagged != nil {
			det.Flagged = *flagged
		}
		s.details[key] = det
	}
	s.mu.Unlock()
	return nil
}

func (s *Service) DeleteMessage(folder string, uid uint32) error {
	if folder == "" {
		folder = "INBOX"
	}
	user, pass, err := s.credentials()
	if err != nil {
		return err
	}
	c, err := dialIMAP(user, pass)
	if err != nil {
		return err
	}
	defer func() {
		_ = c.Logout().Wait()
		_ = c.Close()
	}()

	if _, err := c.Select(folder, nil).Wait(); err != nil {
		return err
	}
	var uidSet imap.UIDSet
	uidSet.AddNum(imap.UID(uid))

	if !strings.EqualFold(folder, "Trash") {
		if _, err := c.Move(uidSet, "Trash").Wait(); err != nil {
			// Fallback to delete + expunge
			if err2 := c.Store(uidSet, &imap.StoreFlags{Op: imap.StoreFlagsAdd, Silent: true, Flags: []imap.Flag{imap.FlagDeleted}}, nil).Close(); err2 != nil {
				return err
			}
			_ = c.Expunge().Close()
		}
	} else {
		if err := c.Store(uidSet, &imap.StoreFlags{Op: imap.StoreFlagsAdd, Silent: true, Flags: []imap.Flag{imap.FlagDeleted}}, nil).Close(); err != nil {
			return err
		}
		_ = c.Expunge().Close()
	}

	s.mu.Lock()
	if m, ok := s.summaries[folder]; ok {
		delete(m, uid)
	}
	delete(s.details, fmt.Sprintf("%s:%d", folder, uid))
	if s.folderTotals[folder] > 0 {
		s.folderTotals[folder]--
	}
	s.mu.Unlock()
	return nil
}
