package db

import (
	"context" // обязательно задавать контекст при подключении к базе данных
	"time"    // чтобы задавать таймаут в контексте

	"github.com/jackc/pgx/v5/pgxpool" // тут пакет pgx (для Pool)
)

func InitDBPool(db_address string) (*pgxpool.Pool, error) { // db_address строка в формате "postgres://имя_пользователя:пароль@localhost:5432/ttt"

	// создаём контекст, он необходим для любой операции с pgx
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second) // этот контекст автоматически прервёт запрос через 3 секунды
	defer cancel()

	pool, err := pgxpool.New(ctx, db_address)
	if err != nil {
		return nil, err
	}

	err = pool.Ping(ctx)
	if err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}
