package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type Client struct {
	Base   string
	APIKey string
	Client *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		Base:   "https://api.improvmx.com/v3",
		APIKey: apiKey,
		Client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) do(method, path string, body interface{}) ([]byte, error) {
	var buf io.Reader
	if body != nil {
		js, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		buf = bytes.NewReader(js)
	}
	url := c.Base + path
	req, err := http.NewRequest(method, url, buf)
	if err != nil {
		return nil, err
	}
	// Basic auth: username "api", password = API key
	auth := base64.StdEncoding.EncodeToString([]byte("api:"+c.APIKey))
	req.Header.Set("Authorization", "Basic "+auth)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return b, nil
}

func loadConfig() string {
	if key := os.Getenv("IMPROVMX_API_KEY"); key != "" {
		return key
	}
	return ""
}

func main() {
	root := &cobra.Command{
		Use:   "improvmx",
		Short: "ImprovMX API CLI",
		Long:  "Manage email forwarding domains, aliases, rules, logs, and credentials. Base: https://api.improvmx.com/v3. Auth via IMPROVMX_API_KEY.",
	}

	// Account
	accountCmd := &cobra.Command{
		Use:   "account",
		Short: "Get account details",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			client := NewClient(key)
			out, err := client.do("GET", "/account", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(accountCmd)

	// Domains
	domainListCmd := &cobra.Command{
		Use:   "domain-list",
		Short: "List domains",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			client := NewClient(key)
			out, err := client.do("GET", "/domains", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(domainListCmd)

	domainAddCmd := &cobra.Command{
		Use:   "domain-add <domain> [--notification-email <email>] [--whitelabel <parent-domain>]",
		Short: "Add a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			notify, _ := cmd.Flags().GetString("notification-email")
			white, _ := cmd.Flags().GetString("whitelabel")
			payload := map[string]string{"domain": args[0]}
			if notify != "" {
				payload["notification_email"] = notify
			}
			if white != "" {
				payload["whitelabel"] = white
			}
			client := NewClient(key)
			out, err := client.do("POST", "/domains", payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	domainAddCmd.Flags().String("notification-email", "", "Email for notifications")
	domainAddCmd.Flags().String("whitelabel", "", "Parent domain for whitelabel")
	root.AddCommand(domainAddCmd)

	domainGetCmd := &cobra.Command{
		Use:   "domain-get <domain>",
		Short: "Get domain details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			client := NewClient(key)
			out, err := client.do("GET", "/domains/"+args[0], nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(domainGetCmd)

	domainUpdateCmd := &cobra.Command{
		Use:   "domain-update <domain> [--notification-email <email>] [--whitelabel <parent>]",
		Short: "Update domain settings",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			notify, _ := cmd.Flags().GetString("notification-email")
			white, _ := cmd.Flags().GetString("whitelabel")
			payload := make(map[string]string)
			if notify != "" {
				payload["notification_email"] = notify
			}
			if white != "" {
				payload["whitelabel"] = white
			}
			if len(payload) == 0 {
				return fmt.Errorf("no update fields provided")
			}
			client := NewClient(key)
			out, err := client.do("PUT", "/domains/"+args[0], payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	domainUpdateCmd.Flags().String("notification-email", "", "Email for notifications")
	domainUpdateCmd.Flags().String("whitelabel", "", "Parent domain for whitelabel")
	root.AddCommand(domainUpdateCmd)

	domainDeleteCmd := &cobra.Command{
		Use:   "domain-delete <domain>",
		Short: "Delete a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			client := NewClient(key)
			out, err := client.do("DELETE", "/domains/"+args[0], nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(domainDeleteCmd)

	domainCheckCmd := &cobra.Command{
		Use:   "domain-check <domain>",
		Short: "Check MX/DNS configuration",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			client := NewClient(key)
			out, err := client.do("GET", "/domains/"+args[0]+"/check", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(domainCheckCmd)

	// Aliases
	aliasListCmd := &cobra.Command{
		Use:   "alias-list <domain> [--alias <alias>] [--search <text>] [--page <n>]",
		Short: "List aliases for a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			client := NewClient(key)
			path := "/domains/" + args[0] + "/aliases"
			// Build query params
			q := make(map[string]string)
			if alias, _ := cmd.Flags().GetString("alias"); alias != "" {
				q["alias"] = alias
			}
			if search, _ := cmd.Flags().GetString("search"); search != "" {
				q["q"] = search
			}
			if page, _ := cmd.Flags().GetInt("page"); page > 0 {
				q["page"] = fmt.Sprintf("%d", page)
			}
			if len(q) > 0 {
				path += "?"
				first := true
				for k, v := range q {
					if !first {
						path += "&"
					}
					first = false
					path += k + "=" + v
				}
			}
			out, err := client.do("GET", path, nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	aliasListCmd.Flags().String("alias", "", "Filter by alias name prefix")
	aliasListCmd.Flags().String("search", "", "Search text")
	aliasListCmd.Flags().Int("page", 0, "Page number")
	root.AddCommand(aliasListCmd)

	aliasAddCmd := &cobra.Command{
		Use:   "alias-add <domain> <alias> <forward>",
		Short: "Add an alias",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			payload := map[string]string{
				"alias":   args[1],
				"forward": args[2],
			}
			client := NewClient(key)
			out, err := client.do("POST", "/domains/"+args[0]+"/aliases", payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(aliasAddCmd)

	aliasGetCmd := &cobra.Command{
		Use:   "alias-get <domain> <alias>",
		Short: "Get alias details (alias can be name or ID)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			client := NewClient(key)
			out, err := client.do("GET", "/domains/"+args[0]+"/aliases/"+args[1], nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(aliasGetCmd)

	aliasUpdateCmd := &cobra.Command{
		Use:   "alias-update <domain> <alias> <forward>",
		Short: "Update alias forward destination",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			payload := map[string]string{"forward": args[2]}
			client := NewClient(key)
			out, err := client.do("PUT", "/domains/"+args[0]+"/aliases/"+args[1], payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(aliasUpdateCmd)

	aliasDeleteCmd := &cobra.Command{
		Use:   "alias-delete <domain> <alias>",
		Short: "Delete an alias",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			client := NewClient(key)
			out, err := client.do("DELETE", "/domains/"+args[0]+"/aliases/"+args[1], nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(aliasDeleteCmd)

	aliasDeleteAllCmd := &cobra.Command{
		Use:   "alias-delete-all <domain>",
		Short: "Delete all aliases for a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			client := NewClient(key)
			out, err := client.do("DELETE", "/domains/"+args[0]+"/aliases/aliases-all", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(aliasDeleteAllCmd)

	aliasBulkCmd := &cobra.Command{
		Use:   "alias-bulk <domain> <json>",
		Short: "Bulk modify aliases (json with behavior and aliases array)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			var payload interface{}
			if err := json.Unmarshal([]byte(args[1]), &payload); err != nil {
				return fmt.Errorf("invalid JSON: %w", err)
			}
			client := NewClient(key)
			out, err := client.do("POST", "/domains/"+args[0]+"/aliases/bulk", payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(aliasBulkCmd)

	// Rules
	ruleListCmd := &cobra.Command{
		Use:   "rule-list <domain> [--search <text>] [--page <n>]",
		Short: "List rules for a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			client := NewClient(key)
			path := "/domains/" + args[0] + "/rules"
			q := make(map[string]string)
			if search, _ := cmd.Flags().GetString("search"); search != "" {
				q["search"] = search
			}
			if page, _ := cmd.Flags().GetInt("page"); page > 0 {
				q["page"] = fmt.Sprintf("%d", page)
			}
			if len(q) > 0 {
				path += "?"
				first := true
				for k, v := range q {
					if !first {
						path += "&"
					}
					first = false
					path += k + "=" + v
				}
			}
			out, err := client.do("GET", path, nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	ruleListCmd.Flags().String("search", "", "Filter by string")
	ruleListCmd.Flags().Int("page", 0, "Page number")
	root.AddCommand(ruleListCmd)

	ruleAddCmd := &cobra.Command{
		Use:   "rule-add <domain> <json-config>",
		Short: "Add a rule (pass JSON config with type and config fields)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			var payload map[string]interface{}
			if err := json.Unmarshal([]byte(args[1]), &payload); err != nil {
				return fmt.Errorf("invalid JSON: %w", err)
			}
			client := NewClient(key)
			out, err := client.do("POST", "/domains/"+args[0]+"/rules", payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(ruleAddCmd)

	ruleGetCmd := &cobra.Command{
		Use:   "rule-get <domain> <rule-id>",
		Short: "Get a rule by ID",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			client := NewClient(key)
			out, err := client.do("GET", "/domains/"+args[0]+"/rules/"+args[1], nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(ruleGetCmd)

	ruleUpdateCmd := &cobra.Command{
		Use:   "rule-update <domain> <rule-id> <json-config>",
		Short: "Update a rule (partial config)",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			var payload map[string]interface{}
			if err := json.Unmarshal([]byte(args[2]), &payload); err != nil {
				return fmt.Errorf("invalid JSON: %w", err)
			}
			client := NewClient(key)
			out, err := client.do("PUT", "/domains/"+args[0]+"/rules/"+args[1], payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(ruleUpdateCmd)

	ruleDeleteCmd := &cobra.Command{
		Use:   "rule-delete <domain> <rule-id>",
		Short: "Delete a rule",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			client := NewClient(key)
			out, err := client.do("DELETE", "/domains/"+args[0]+"/rules/"+args[1], nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(ruleDeleteCmd)

	ruleDeleteAllCmd := &cobra.Command{
		Use:   "rule-delete-all <domain>",
		Short: "Delete all rules for a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			client := NewClient(key)
			out, err := client.do("DELETE", "/domains/"+args[0]+"/rules-all", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(ruleDeleteAllCmd)

	ruleBulkCmd := &cobra.Command{
		Use:   "rule-bulk <domain> <json>",
		Short: "Bulk modify rules (json with behavior and rules array)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			var payload interface{}
			if err := json.Unmarshal([]byte(args[1]), &payload); err != nil {
				return fmt.Errorf("invalid JSON: %w", err)
			}
			client := NewClient(key)
			out, err := client.do("POST", "/domains/"+args[0]+"/rules/bulk", payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(ruleBulkCmd)

	// Logs
	logDomainCmd := &cobra.Command{
		Use:   "log-domain <domain> [--cursor <cursor>]",
		Short: "Get domain logs",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			client := NewClient(key)
			path := "/domains/" + args[0] + "/logs"
			if cursor, _ := cmd.Flags().GetString("cursor"); cursor != "" {
				path += "?next_cursor=" + cursor
			}
			out, err := client.do("GET", path, nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	logDomainCmd.Flags().String("cursor", "", "Pagination cursor")
	root.AddCommand(logDomainCmd)

	logAliasCmd := &cobra.Command{
		Use:   "log-alias <domain> <alias> [--cursor <cursor>]",
		Short: "Get logs for a specific alias",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			client := NewClient(key)
			path := "/domains/" + args[0] + "/logs/" + args[1]
			if cursor, _ := cmd.Flags().GetString("cursor"); cursor != "" {
				path += "?next_cursor=" + cursor
			}
			out, err := client.do("GET", path, nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	logAliasCmd.Flags().String("cursor", "", "Pagination cursor")
	root.AddCommand(logAliasCmd)

	logSearchCmd := &cobra.Command{
		Use:   "log-search <domain> --after <unix> --before <unix> [--filter <all|failure>] [--text <keyword>] [--order <asc|desc>]",
		Short: "Search domain logs with filters",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			after, _ := cmd.Flags().GetInt("after")
			before, _ := cmd.Flags().GetInt("before")
			filter, _ := cmd.Flags().GetString("filter")
			text, _ := cmd.Flags().GetString("text")
			order, _ := cmd.Flags().GetString("order")
			if after == 0 || before == 0 {
				return fmt.Errorf("--after and --before are required")
			}
			base := "/domains/" + args[0] + "/logs/search?after=" + fmt.Sprintf("%d", after) + "&before=" + fmt.Sprintf("%d", before)
			first := true
			if filter != "" {
				base += "&filter=" + filter
				first = false
			}
			if text != "" {
				sep := "&"
				if first {
					sep = "?"
					first = false
				}
				base += sep + "text=" + text
			}
			if order != "" {
				sep := "&"
				if first {
					sep = "?"
					first = false
				}
				base += sep + "order=" + order
			}
			client := NewClient(key)
			out, err := client.do("GET", base, nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	logSearchCmd.Flags().Int("after", 0, "Unix timestamp (seconds)")
	logSearchCmd.Flags().Int("before", 0, "Unix timestamp (seconds)")
	logSearchCmd.Flags().String("filter", "all", "Filter: all or failure")
	logSearchCmd.Flags().String("text", "", "Keyword to match")
	logSearchCmd.Flags().String("order", "desc", "Order: asc or desc")
	root.AddCommand(logSearchCmd)

	// Credentials (SMTP)
	credListCmd := &cobra.Command{
		Use:   "cred-list <domain>",
		Short: "List SMTP credentials",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			client := NewClient(key)
			out, err := client.do("GET", "/domains/"+args[0]+"/credentials", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(credListCmd)

	credAddCmd := &cobra.Command{
		Use:   "cred-add <domain> <username> <password>",
		Short: "Add SMTP credential",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			payload := map[string]string{
				"username": args[1],
				"password": args[2],
			}
			client := NewClient(key)
			out, err := client.do("POST", "/domains/"+args[0]+"/credentials", payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(credAddCmd)

	credUpdateCmd := &cobra.Command{
		Use:   "cred-update <domain> <username> <password>",
		Short: "Update SMTP credential password",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			payload := map[string]string{"password": args[2]}
			client := NewClient(key)
			out, err := client.do("PUT", "/domains/"+args[0]+"/credentials/"+args[1], payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(credUpdateCmd)

	credDeleteCmd := &cobra.Command{
		Use:   "cred-delete <domain> <username>",
		Short: "Delete SMTP credential",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("IMPROVMX_API_KEY not set")
			}
			client := NewClient(key)
			out, err := client.do("DELETE", "/domains/"+args[0]+"/credentials/"+args[1], nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	root.AddCommand(credDeleteCmd)

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}