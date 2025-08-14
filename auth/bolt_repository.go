package auth

// Move to db subdirectory later if necessary

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/boltdb/bolt"
)

var (
	ErrUserNotFound      = errors.New("User Not Found")
	ErrUserAlreadyExists = errors.New("User Already Exists")
)

type BoltAuthRepository struct {
	usersDB *bolt.DB
}

func NewBoltAuthRepository(dbPath string) (*BoltAuthRepository, error) {
	// Open database with the provided path
	db, err := bolt.Open(dbPath, 0600, &bolt.Options{Timeout: 1 * time.Second})
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Create both buckets in a single transaction
	err = db.Update(func(tx *bolt.Tx) error {
		// Create users bucket
		if _, err := tx.CreateBucketIfNotExists([]byte("users")); err != nil {
			return fmt.Errorf("failed to create users bucket: %w", err)
		}
		// Create username_index bucket for fast username lookups
		if _, err := tx.CreateBucketIfNotExists([]byte("username_index")); err != nil {
			return fmt.Errorf("failed to create username_index bucket: %w", err)
		}
		return nil
	})

	if err != nil {
		// Clean up on error
		db.Close()
		return nil, err
	}

	return &BoltAuthRepository{
		usersDB: db,
	}, nil
}

// Close database connection
func (s *BoltAuthRepository) Close() error {
	err := s.usersDB.Close()
	if err != nil {
		// TODO: Add structured logging with log.Logger from go-kit/log
		fmt.Printf("Error closing users database: %v\n", err)
		return err
	}
	return nil
}

// CreateUser adds a new user to the store and updates the username index
func (s *BoltAuthRepository) CreateUser(ctx context.Context, user *User) error {
	// Check context before starting transactions
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("context cancelled before create: %w", err)
	}
	// Closure for db transactions
	return s.usersDB.Update(func(tx *bolt.Tx) error {

		usersBucket := tx.Bucket([]byte("users"))
		indexBucket := tx.Bucket([]byte("username_index"))

		// Check if user already exists using the username index
		userID := indexBucket.Get([]byte(user.Username))
		if userID != nil {
			return ErrUserAlreadyExists
		}

		// Create user
		encodedUser, err := json.Marshal(user)
		if err != nil {
			return err
		}
		err = usersBucket.Put([]byte(user.UserID), encodedUser)
		if err != nil {
			return err
		}

		// Update username index
		return indexBucket.Put([]byte(user.Username), []byte(user.UserID))
	})
}

// GetUserByUsername retreives a user by username
func (s *BoltAuthRepository) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	// Check context before starting operation
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("context cancelled: %w", err)
	}

	var user User
	err := s.usersDB.View(func(tx *bolt.Tx) error {
		indexBucket := tx.Bucket([]byte("username_index"))
		usersBucket := tx.Bucket([]byte("users"))

		// Get user ID from username index
		userID := indexBucket.Get([]byte(username))
		if userID == nil {
			return ErrUserNotFound
		}

		// Get user data by ID
		userData := usersBucket.Get(userID)
		if userData == nil {
			return ErrUserNotFound
		}
		return json.Unmarshal(userData, &user)
	})
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByID retrieves a user by ID
func (s *BoltAuthRepository) GetUserByID(ctx context.Context, userID string) (*User, error) {
	// Check context before starting operation
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("context cancelled: %w", err)
	}

	var user User
	err := s.usersDB.View(func(tx *bolt.Tx) error {
		usersBucket := tx.Bucket([]byte("users"))

		// Get user data by userID
		userData := usersBucket.Get([]byte(userID))
		if userData == nil {
			return ErrUserNotFound
		}
		return json.Unmarshal(userData, &user)
	})
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser updates an existing user
func (s *BoltAuthRepository) UpdateUser(ctx context.Context, user *User) error {
	// Check context before starting operation
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("context cancelled: %w", err)
	}

	return s.usersDB.Update(func(tx *bolt.Tx) error {
		usersBucket := tx.Bucket([]byte("users"))
		indexBucket := tx.Bucket([]byte("username_index"))

		// Check if user exists
		userData := usersBucket.Get([]byte(user.UserID))
		if userData == nil {
			return ErrUserNotFound
		}

		// Update user data
		encodedUser, err := json.Marshal(user)
		if err != nil {
			return err
		}
		err = usersBucket.Put([]byte(user.UserID), encodedUser)
		if err != nil {
			return err
		}

		// Check context again before potentially expensive index update
		select {
		case <-ctx.Done():
			return fmt.Errorf("context cancelled during update: %w", ctx.Err())
		default:
		}

		// Update username index if username changed
		var oldUser User
		err = json.Unmarshal(userData, &oldUser)
		if err != nil {
			return err
		}
		if oldUser.Username != user.Username {
			err = indexBucket.Delete([]byte(oldUser.Username))
			if err != nil {
				return err
			}
			err = indexBucket.Put([]byte(user.Username), []byte(user.UserID))
			if err != nil {
				return err
			}
		}
		return nil
	})
}

// DeleteUser removes a user from the store
func (s *BoltAuthRepository) DeleteUser(ctx context.Context, id string) error {
	// Check context before starting operation
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("context cancelled: %w", err)
	}

	return s.usersDB.Update(func(tx *bolt.Tx) error {
		usersBucket := tx.Bucket([]byte("users"))
		indexBucket := tx.Bucket([]byte("username_index"))

		// Check if user exists
		userData := usersBucket.Get([]byte(id))
		if userData == nil {
			return ErrUserNotFound
		}

		// Delete user from users bucket
		err := usersBucket.Delete([]byte(id))
		if err != nil {
			return err
		}

		// Remove username from index
		var user User
		err = json.Unmarshal(userData, &user)
		if err != nil {
			return err
		}
		return indexBucket.Delete([]byte(user.Username))
	})
}

// ListUsers returns a slice of all users
// func (s *BoltAuthRepository) ListUsers(ctx context.Context) ([]*User, error) {
// 	var users []*User
// 	err := s.usersDB.View(func(tx *bolt.Tx) error {
// 		b := tx.Bucket([]byte("users"))
// 		return b.ForEach(func(k, v []byte) error {
// 			var user User
// 			if err := json.Unmarshal(v, &user); err != nil {
// 				return err
// 			}
// 			users = append(users, user)
// 			return nil
// 		})
// 	})
// 	if err != nil {
// 		return nil, err
// 	}
// 	return users, nil
// }
