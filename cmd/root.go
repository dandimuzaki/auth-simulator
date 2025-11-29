package cmd

import (
	"fmt"
	"os"

	"github.com/dandimuzaki/auth-simulator/cmd/dto"
	"github.com/dandimuzaki/auth-simulator/cmd/handler"
	"github.com/dandimuzaki/auth-simulator/service"
	"github.com/spf13/cobra"
)

var (
	name, email, phoneNumber, password string

	rootCmd = &cobra.Command{
		Use: "user",
		Short: "Register and Login Simulator",
	}
)

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	service := service.NewUserService()
	handler := handler.NewUserHandler(service)

	var registerCmd = &cobra.Command{
		Use: "reg",
		Short: "Register your account",
		Run: func(cmd *cobra.Command, args []string) {
			// Validate if input field is missing
			if name == "" || email == "" || phoneNumber == "" || password == "" {
				fmt.Println("\033[31m[FAILED] Name, email, phone number, and password is required\033[0m")
				return
			}

			req := dto.RegisterRequest{name, email, phoneNumber, password}
			msg := handler.Register(req)
			fmt.Println(msg)
		},
	}

	registerCmd.Flags().StringVarP(&name, "name", "n", "", "fullname")
	registerCmd.Flags().StringVarP(&email, "email", "e", "", "email")
	registerCmd.Flags().StringVarP(&phoneNumber, "phone", "p", "", "phone number")
	registerCmd.Flags().StringVarP(&password, "password", "w", "", "password")
	rootCmd.AddCommand(registerCmd)

	var loginCmd = &cobra.Command{
		Use: "log",
		Short: "Login your account",
		Run: func(cmd *cobra.Command, args []string) {
			// Validate if input field is missing
			if email == "" || password == "" {
				fmt.Println("\033[31m[FAILED] Email and password is required\033[0m")
				return
			}

			req := dto.LoginRequest{email, password}
			msg := handler.Login(req)
			fmt.Println(msg)
		},
	}

	loginCmd.Flags().StringVarP(&email, "email", "e", "", "email")
	loginCmd.Flags().StringVarP(&password, "password", "w", "", "password")
	rootCmd.AddCommand(loginCmd)
}