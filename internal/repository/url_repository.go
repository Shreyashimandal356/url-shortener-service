package repository

import (
    "context"
    "crypto/sha256"
    "encoding/hex"
    "errors"
    "fmt"
    "net/netip"
    "strings"
    "time"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"

    "url-shortener/internal/models"
)

type URLRepository struct {
    pool *pgxpool.Pool
    salt string
}

func NewURLRepository(pool *pgxpool.Pool, salt string) *URLRepository {
    return &URLRepository{pool: pool, salt: salt}
}

func (r *URLRepository) Create(ctx context.Context, code, original string, expiresAt *time.Time) (*models.URL, error) {
    row := r.pool.QueryRow(ctx,
        `INSERT INTO urls (code, original_url, expires_at) VALUES ($1,$2,$3) RETURNING id, created_at`,
        code, original, expiresAt,
    )
    var m models.URL
    m.Code = code
    m.Original = original
    m.ExpiresAt = expiresAt
    if err := row.Scan(&m.ID, &m.CreatedAt); err != nil {
        return nil, err
    }
    return &m, nil
}

func (r *URLRepository) GetByCode(ctx context.Context, code string) (*models.URL, error) {
    row := r.pool.QueryRow(ctx,
        `SELECT id, code, original_url, created_at, expires_at, click_count, last_accessed_at FROM urls WHERE code=$1`, code,
    )
    var m models.URL
    if err := row.Scan(&m.ID, &m.Code, &m.Original, &m.CreatedAt, &m.ExpiresAt, &m.ClickCount, &m.LastAccess); err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, nil
        }
        return nil, err
    }
    return &m, nil
}

func (r *URLRepository) Exists(ctx context.Context, code string) (bool, error) {
    row := r.pool.QueryRow(ctx, `SELECT 1 FROM urls WHERE code=$1`, code)
    var one int
    if err := row.Scan(&one); err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return false, nil
        }
        return false, err
    }
    return true, nil
}

func (r *URLRepository) RecordClick(ctx context.Context, urlID int64, ip string, ua string, ref string) error {
    addr := ip
    if i := strings.LastIndex(ip, ":"); i != -1 {
        addr = ip[:i]
    }
    if parsed, err := netip.ParseAddr(addr); err == nil {
        addr = parsed.String()
    }
    h := sha256.Sum256([]byte(r.salt + "|" + addr))
    ipHash := hex.EncodeToString(h[:])

    batch := &pgx.Batch{}
    batch.Queue(`INSERT INTO clicks (url_id, ip_hash, user_agent, referer) VALUES ($1,$2,$3,$4)`, urlID, ipHash, ua, ref)
    batch.Queue(`UPDATE urls SET click_count = click_count + 1, last_accessed_at = now() WHERE id=$1`, urlID)
    br := r.pool.SendBatch(ctx, batch)
    if _, err := br.Exec(); err != nil { br.Close(); return err }
    if _, err := br.Exec(); err != nil { br.Close(); return err }
    return br.Close()
}

func (r *URLRepository) StatsByCode(ctx context.Context, code string) (*models.URLStats, error) {
    row := r.pool.QueryRow(ctx, `
        SELECT u.code, u.original_url, u.created_at, u.expires_at, u.click_count, u.last_accessed_at,
               (SELECT COUNT(DISTINCT ip_hash) FROM clicks WHERE url_id = u.id) AS unique_visitors
        FROM urls u WHERE u.code=$1
    `, code)
    var s models.URLStats
    if err := row.Scan(&s.Code, &s.Original, &s.CreatedAt, &s.ExpiresAt, &s.ClickCount, &s.LastAccess, &s.UniqueVisitors); err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, nil
        }
        return nil, err
    }
    return &s, nil
}

func (r *URLRepository) DeleteByCode(ctx context.Context, code string) (bool, error) {
    ct, err := r.pool.Exec(ctx, `DELETE FROM urls WHERE code=$1`, code)
    if err != nil { return false, err }
    return ct.RowsAffected() > 0, nil
}
