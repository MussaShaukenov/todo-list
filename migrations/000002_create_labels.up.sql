CREATE TABLE IF NOT EXISTS labels (
    id     UUID PRIMARY KEY,
    name   TEXT NOT NULL CHECK (length(btrim(name)) > 0),
    colour TEXT NOT NULL CHECK (colour ~ '^#[0-9A-Fa-f]{6}$')
);

-- Join table for the many-to-many task<->label association. A task may carry
-- many labels and a label many tasks; the composite primary key makes each pair
-- unique and lets Assign be idempotent via ON CONFLICT DO NOTHING.
--
-- Both foreign keys cascade on delete: deleting a label removes its association
-- rows (leaving the referenced todos intact), and deleting a todo removes its
-- association rows (leaving the labels intact).
CREATE TABLE IF NOT EXISTS task_labels (
    task_id  UUID NOT NULL REFERENCES todos (id) ON DELETE CASCADE,
    label_id UUID NOT NULL REFERENCES labels (id) ON DELETE CASCADE,
    PRIMARY KEY (task_id, label_id)
);

-- Index the label side so "which tasks carry this label" and cascading label
-- deletes are efficient; the composite PK already covers the task side.
CREATE INDEX IF NOT EXISTS idx_task_labels_label_id ON task_labels (label_id);
