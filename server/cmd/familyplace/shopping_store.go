package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func (s *postgresStore) listShoppingLists(ctx context.Context, userID string) ([]shoppingList, error) {
	rows, err := s.pool.Query(ctx, `
SELECT l.id, l.name, l.list_type, l.owner_id, l.created_at
FROM shopping_lists l
WHERE l.owner_id = $1
   OR EXISTS (
       SELECT 1 FROM shopping_list_members m
       WHERE m.list_id = l.id AND m.user_id = $1
   )
   OR EXISTS (
       SELECT 1 FROM users u
       WHERE u.id = $1 AND u.role = 'admin'
   )
ORDER BY l.created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list shopping lists: %w", err)
	}
	defer rows.Close()

	lists := make([]shoppingList, 0)
	for rows.Next() {
		var list shoppingList
		if err := rows.Scan(&list.ID, &list.Name, &list.ListType, &list.OwnerID, &list.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan shopping list: %w", err)
		}
		lists = append(lists, list)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate shopping lists: %w", err)
	}
	return lists, nil
}

func (s *postgresStore) createShoppingList(
	ctx context.Context,
	userID string,
	name string,
	listType string,
) (*shoppingList, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin shopping list: %w", err)
	}
	defer tx.Rollback(ctx)

	listID, err := randomToken()
	if err != nil {
		return nil, fmt.Errorf("create shopping list id: %w", err)
	}
	var list shoppingList
	err = tx.QueryRow(ctx, `
INSERT INTO shopping_lists (id, name, list_type, owner_id)
VALUES ($1, $2, $3, $4)
RETURNING id, name, list_type, owner_id, created_at`,
		listID,
		name,
		listType,
		userID,
	).Scan(&list.ID, &list.Name, &list.ListType, &list.OwnerID, &list.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create shopping list: %w", err)
	}

	if _, err := tx.Exec(ctx, `
INSERT INTO shopping_list_members (
    list_id, user_id, can_add, can_delete, can_order
)
VALUES ($1, $2, TRUE, TRUE, TRUE)`,
		list.ID,
		userID,
	); err != nil {
		return nil, fmt.Errorf("create shopping list owner: %w", err)
	}

	if _, err := tx.Exec(ctx, `
INSERT INTO shopping_items (
    id, list_id, product_name, quantity, description, brand, store, added_by, status
)
SELECT md5(random()::text || clock_timestamp()::text), $2, product_name,
       quantity, description, brand, store, $3, 'new'
FROM shopping_templates
WHERE list_type = $4`,
		list.ID,
		userID,
		listType,
	); err != nil {
		return nil, fmt.Errorf("add shopping templates: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit shopping list: %w", err)
	}
	return &list, nil
}

func (s *postgresStore) getShoppingList(
	ctx context.Context,
	userID string,
	listID string,
) (*shoppingList, []shoppingItem, shoppingPermissions, error) {
	var list shoppingList
	err := s.pool.QueryRow(ctx, `
SELECT l.id, l.name, l.list_type, l.owner_id, l.created_at
FROM shopping_lists l
WHERE l.id = $1
  AND (
      l.owner_id = $2
      OR EXISTS (
          SELECT 1 FROM shopping_list_members m
          WHERE m.list_id = l.id AND m.user_id = $2
      )
      OR EXISTS (
          SELECT 1 FROM users u
          WHERE u.id = $2 AND u.role = 'admin'
      )
  )`,
		listID,
		userID,
	).Scan(&list.ID, &list.Name, &list.ListType, &list.OwnerID, &list.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, shoppingPermissions{}, errors.New("shopping list not found")
	}
	if err != nil {
		return nil, nil, shoppingPermissions{}, fmt.Errorf("get shopping list: %w", err)
	}

	var permissions shoppingPermissions
	err = s.pool.QueryRow(ctx, `
SELECT
    CASE
        WHEN u.role = 'admin' OR l.owner_id = $2 THEN TRUE
        ELSE COALESCE(m.can_add, FALSE)
    END,
    CASE
        WHEN u.role = 'admin' OR l.owner_id = $2 THEN TRUE
        ELSE COALESCE(m.can_delete, FALSE)
    END,
    CASE
        WHEN u.role = 'admin' OR l.owner_id = $2 THEN TRUE
        ELSE COALESCE(m.can_order, FALSE)
    END,
    CASE
        WHEN u.role = 'admin' OR l.owner_id = $2 THEN TRUE
        ELSE FALSE
    END
FROM users u
JOIN shopping_lists l ON l.id = $1
LEFT JOIN shopping_list_members m ON m.list_id = l.id AND m.user_id = u.id
WHERE u.id = $2`,
		listID,
		userID,
	).Scan(
		&permissions.CanAdd,
		&permissions.CanDelete,
		&permissions.CanOrder,
		&permissions.CanShare,
	)
	if err != nil {
		return nil, nil, shoppingPermissions{}, fmt.Errorf("get shopping permissions: %w", err)
	}

	rows, err := s.pool.Query(ctx, `
SELECT i.id, i.product_name, i.quantity, i.description, i.brand, i.store,
       u.name, i.added_at, i.status
FROM shopping_items i
JOIN users u ON u.id = i.added_by
WHERE i.list_id = $1
ORDER BY i.added_at`,
		listID,
	)
	if err != nil {
		return nil, nil, shoppingPermissions{}, fmt.Errorf("list shopping items: %w", err)
	}
	defer rows.Close()

	items := make([]shoppingItem, 0)
	for rows.Next() {
		var item shoppingItem
		if err := rows.Scan(
			&item.ID,
			&item.ProductName,
			&item.Quantity,
			&item.Description,
			&item.Brand,
			&item.Store,
			&item.AddedBy,
			&item.AddedAt,
			&item.Status,
		); err != nil {
			return nil, nil, shoppingPermissions{}, fmt.Errorf("scan shopping item: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, shoppingPermissions{}, fmt.Errorf("iterate shopping items: %w", err)
	}
	return &list, items, permissions, nil
}

func (s *postgresStore) addShoppingItem(
	ctx context.Context,
	listID string,
	userID string,
	productName string,
	quantity string,
	description string,
	brand string,
	store string,
) error {
	itemID, err := randomToken()
	if err != nil {
		return fmt.Errorf("create shopping item id: %w", err)
	}
	if _, err := s.pool.Exec(ctx, `
INSERT INTO shopping_items (
    id, list_id, product_name, quantity, description, brand, store, added_by, status
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'new')`,
		itemID,
		listID,
		productName,
		quantity,
		description,
		brand,
		store,
		userID,
	); err != nil {
		return fmt.Errorf("add shopping item: %w", err)
	}
	return nil
}

func (s *postgresStore) updateShoppingItemStatus(ctx context.Context, itemID string, status string) error {
	if _, err := s.pool.Exec(ctx, `
UPDATE shopping_items
SET status = $2, updated_at = NOW()
WHERE id = $1`,
		itemID,
		status,
	); err != nil {
		return fmt.Errorf("update shopping item status: %w", err)
	}
	return nil
}

func (s *postgresStore) deleteShoppingItem(ctx context.Context, itemID string) error {
	if _, err := s.pool.Exec(ctx, `
UPDATE shopping_items
SET status = 'deleted', updated_at = NOW()
WHERE id = $1`,
		itemID,
	); err != nil {
		return fmt.Errorf("delete shopping item: %w", err)
	}
	return nil
}

func (s *postgresStore) duplicateShoppingList(
	ctx context.Context,
	listID string,
	userID string,
) (*shoppingList, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin duplicate shopping list: %w", err)
	}
	defer tx.Rollback(ctx)

	var source shoppingList
	err = tx.QueryRow(ctx, `
SELECT id, name, list_type, owner_id, created_at
FROM shopping_lists
WHERE id = $1`,
		listID,
	).Scan(&source.ID, &source.Name, &source.ListType, &source.OwnerID, &source.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("get source shopping list: %w", err)
	}

	newID, err := randomToken()
	if err != nil {
		return nil, fmt.Errorf("create duplicate list id: %w", err)
	}
	var duplicate shoppingList
	err = tx.QueryRow(ctx, `
INSERT INTO shopping_lists (id, name, list_type, owner_id)
VALUES ($1, $2, $3, $4)
RETURNING id, name, list_type, owner_id, created_at`,
		newID,
		source.Name+" (copy)",
		source.ListType,
		userID,
	).Scan(&duplicate.ID, &duplicate.Name, &duplicate.ListType, &duplicate.OwnerID, &duplicate.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create duplicate shopping list: %w", err)
	}
	if _, err := tx.Exec(ctx, `
INSERT INTO shopping_list_members (list_id, user_id, can_add, can_delete, can_order)
VALUES ($1, $2, TRUE, TRUE, TRUE)`,
		duplicate.ID,
		userID,
	); err != nil {
		return nil, fmt.Errorf("create duplicate owner: %w", err)
	}
	if _, err := tx.Exec(ctx, `
INSERT INTO shopping_items (
    id, list_id, product_name, quantity, description, brand, store, added_by, status
)
SELECT md5(random()::text || clock_timestamp()::text), $2, product_name,
       quantity, description, brand, store, $3, 'new'
FROM shopping_items
WHERE list_id = $4`,
		duplicate.ID,
		userID,
		listID,
	); err != nil {
		return nil, fmt.Errorf("copy duplicate items: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit duplicate shopping list: %w", err)
	}
	return &duplicate, nil
}

func (s *postgresStore) copyShoppingItems(
	ctx context.Context,
	sourceListID string,
	targetListID string,
	userID string,
	itemIDs []string,
) error {
	if len(itemIDs) == 0 {
		return errors.New("no items selected")
	}
	if _, err := s.pool.Exec(ctx, `
INSERT INTO shopping_items (
    id, list_id, product_name, quantity, description, brand, store, added_by, status
)
SELECT md5(random()::text || clock_timestamp()::text), $2, product_name,
       quantity, description, brand, store, $3, 'new'
FROM shopping_items
WHERE list_id = $4 AND id = ANY($5::text[])`,
		targetListID,
		userID,
		sourceListID,
		itemIDs,
	); err != nil {
		return fmt.Errorf("copy shopping items: %w", err)
	}
	return nil
}

func (s *postgresStore) shareShoppingList(
	ctx context.Context,
	listID string,
	userID string,
	canAdd bool,
	canDelete bool,
	canOrder bool,
) error {
	if _, err := s.pool.Exec(ctx, `
INSERT INTO shopping_list_members (
    list_id, user_id, can_add, can_delete, can_order
)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (list_id, user_id) DO UPDATE SET
    can_add = EXCLUDED.can_add,
    can_delete = EXCLUDED.can_delete,
    can_order = EXCLUDED.can_order`,
		listID,
		userID,
		canAdd,
		canDelete,
		canOrder,
	); err != nil {
		return fmt.Errorf("share shopping list: %w", err)
	}
	return nil
}

func (s *postgresStore) listShoppingTemplates(ctx context.Context, listType string) ([]shoppingTemplate, error) {
	rows, err := s.pool.Query(ctx, `
SELECT id, list_type, product_name, quantity, description, brand, store
FROM shopping_templates
WHERE list_type = $1
ORDER BY product_name`,
		listType,
	)
	if err != nil {
		return nil, fmt.Errorf("list shopping templates: %w", err)
	}
	defer rows.Close()

	templates := make([]shoppingTemplate, 0)
	for rows.Next() {
		var template shoppingTemplate
		if err := rows.Scan(
			&template.ID,
			&template.ListType,
			&template.ProductName,
			&template.Quantity,
			&template.Description,
			&template.Brand,
			&template.Store,
		); err != nil {
			return nil, fmt.Errorf("scan shopping template: %w", err)
		}
		templates = append(templates, template)
	}
	return templates, nil
}

func (s *postgresStore) createShoppingTemplate(
	ctx context.Context,
	listType string,
	productName string,
	quantity string,
	description string,
	brand string,
	store string,
) error {
	templateID, err := randomToken()
	if err != nil {
		return fmt.Errorf("create shopping template id: %w", err)
	}
	if _, err := s.pool.Exec(ctx, `
INSERT INTO shopping_templates (
    id, list_type, product_name, quantity, description, brand, store
)
VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		templateID,
		listType,
		productName,
		quantity,
		description,
		brand,
		store,
	); err != nil {
		return fmt.Errorf("create shopping template: %w", err)
	}
	return nil
}
