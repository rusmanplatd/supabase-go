package main

import (
	"fmt"
	"log"

	supabase "github.com/rusmanplatd/supabase-go"
	"github.com/rusmanplatd/supabase-go/pkg/auth"
)

func main() {
	// Create a new Supabase client with service role key for admin operations
	client, err := supabase.NewClient(
		"https://your-project.supabase.co",
		"your-service-role-key", // Use service role key for admin operations
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	// Example 1: List all users
	fmt.Println("=== List Users ===")
	userList, err := client.Auth.Admin.ListUsers(&auth.ListUsersParams{
		Page:    1,
		PerPage: 10,
	})
	if err != nil {
		log.Printf("List users error: %v\n", err)
	} else {
		fmt.Printf("Total users: %d\n", len(userList.Users))
		for _, user := range userList.Users {
			fmt.Printf("- %s (%s)\n", user.Email, user.ID)
		}
	}

	// Example 2: Create a new user
	fmt.Println("\n=== Create User ===")
	newUser, err := client.Auth.Admin.CreateUser(&auth.AdminUserAttributes{
		Email:        "admin-created@example.com",
		Password:     "securepassword123",
		EmailConfirm: true, // Auto-confirm email
		UserMetadata: map[string]interface{}{
			"role": "admin",
			"name": "Admin User",
		},
	})
	if err != nil {
		log.Printf("Create user error: %v\n", err)
	} else {
		fmt.Printf("User created: %s\n", newUser.User.Email)
	}

	// Example 3: Get user by ID
	fmt.Println("\n=== Get User By ID ===")
	if newUser != nil && newUser.User != nil {
		user, err := client.Auth.Admin.GetUserById(newUser.User.ID)
		if err != nil {
			log.Printf("Get user error: %v\n", err)
		} else {
			fmt.Printf("User: %s (%s)\n", user.User.Email, user.User.ID)
			fmt.Printf("Metadata: %+v\n", user.User.UserMetadata)
		}
	}

	// Example 4: Update user
	fmt.Println("\n=== Update User ===")
	if newUser != nil && newUser.User != nil {
		updated, err := client.Auth.Admin.UpdateUserById(newUser.User.ID, &auth.AdminUserAttributes{
			UserMetadata: map[string]interface{}{
				"role":   "super_admin",
				"name":   "Super Admin User",
				"active": true,
			},
		})
		if err != nil {
			log.Printf("Update user error: %v\n", err)
		} else {
			fmt.Printf("User updated: %+v\n", updated.User.UserMetadata)
		}
	}

	// Example 5: Invite user by email
	fmt.Println("\n=== Invite User ===")
	invited, err := client.Auth.Admin.InviteUserByEmail("invited@example.com", &auth.InviteOptions{
		Data: map[string]interface{}{
			"invited_by": "admin",
		},
		RedirectTo: "https://your-app.com/welcome",
	})
	if err != nil {
		log.Printf("Invite user error: %v\n", err)
	} else {
		fmt.Printf("User invited: %s\n", invited.User.Email)
	}

	// Example 6: Generate magic link
	fmt.Println("\n=== Generate Magic Link ===")
	link, err := client.Auth.Admin.GenerateLink(&auth.GenerateLinkParams{
		Type:       "magiclink",
		Email:      "user@example.com",
		RedirectTo: "https://your-app.com/dashboard",
	})
	if err != nil {
		log.Printf("Generate link error: %v\n", err)
	} else {
		fmt.Printf("Magic link: %s\n", link.ActionLink)
	}

	// Example 7: Delete user (soft delete)
	fmt.Println("\n=== Delete User ===")
	if newUser != nil && newUser.User != nil {
		deleted, err := client.Auth.Admin.DeleteUser(newUser.User.ID, true)
		if err != nil {
			log.Printf("Delete user error: %v\n", err)
		} else {
			fmt.Printf("User deleted: %s\n", deleted.User.ID)
		}
	}
}
