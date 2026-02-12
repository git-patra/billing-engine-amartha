CREATE DATABASE IF NOT EXISTS billing_engine;
USE billing_engine;

CREATE TABLE IF NOT EXISTS loans (
    id              VARCHAR(36)  PRIMARY KEY,
    principal       BIGINT       NOT NULL,
    interest_rate_pct INT        NOT NULL,
    tenure_weeks    INT          NOT NULL,
    weekly_installment BIGINT    NOT NULL,
    total_repayment BIGINT       NOT NULL,
    outstanding     BIGINT       NOT NULL,
    start_date      DATETIME     NOT NULL,
    status          VARCHAR(20)  NOT NULL DEFAULT 'ACTIVE',
    created_at      DATETIME     NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS repayment_schedules (
    loan_id   VARCHAR(36) NOT NULL,
    week      INT         NOT NULL,
    amount    BIGINT      NOT NULL,
    due_date  DATETIME    NOT NULL,
    PRIMARY KEY (loan_id, week),
    FOREIGN KEY (loan_id) REFERENCES loans(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS payments (
    id              VARCHAR(36)  PRIMARY KEY,
    loan_id         VARCHAR(36)  NOT NULL,
    amount          BIGINT       NOT NULL,
    week            INT          NOT NULL,
    paid_at         DATETIME     NOT NULL,
    idempotency_key VARCHAR(255) NOT NULL,
    UNIQUE KEY uk_idempotency (idempotency_key),
    FOREIGN KEY (loan_id) REFERENCES loans(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
