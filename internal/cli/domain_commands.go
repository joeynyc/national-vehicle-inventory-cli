package cli

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"marketcheck-inventory-pp-cli/internal/store"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

const inventoryResourceType = "marketcheck-vehicle-inventory-search"

func newVinCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "vin <vin>",
		Short:   "Show a cached listing by VIN",
		Example: "  marketcheck-inventory-pp-cli vin 1GCUDEED0PZ000000 --json",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			db, err := store.OpenWithContext(cmd.Context(), defaultDBPath("marketcheck-inventory-pp-cli"))
			if err != nil {
				return fmt.Errorf("opening local database: %w", err)
			}
			defer db.Close()

			data, err := db.Get(inventoryResourceType, args[0])
			if err != nil {
				if err == sql.ErrNoRows {
					return notFoundErr(fmt.Errorf("no cached listing found for VIN %s; run find first", args[0]))
				}
				return err
			}
			return printOutputWithFlags(cmd.OutOrStdout(), data, flags)
		},
	}
	return cmd
}

func newDealersCmd(flags *rootFlags) *cobra.Command {
	var state string
	var make string
	var model string
	var limit int

	cmd := &cobra.Command{
		Use:     "dealers",
		Short:   "List dealers from cached inventory listings",
		Example: "  marketcheck-inventory-pp-cli dealers --state NJ --json",
		RunE: func(cmd *cobra.Command, args []string) error {
			db, err := store.OpenWithContext(cmd.Context(), defaultDBPath("marketcheck-inventory-pp-cli"))
			if err != nil {
				return fmt.Errorf("opening local database: %w", err)
			}
			defer db.Close()

			rows, err := db.Query(
				`SELECT data FROM resources
				 WHERE resource_type = ?
				   AND (? = '' OR LOWER(json_extract(data, '$.dealer.state')) = LOWER(?))
				   AND (? = '' OR LOWER(json_extract(data, '$.build.make')) = LOWER(?))
				   AND (? = '' OR LOWER(json_extract(data, '$.build.model')) LIKE '%' || LOWER(?) || '%')
				 ORDER BY updated_at DESC
				 LIMIT ?`,
				inventoryResourceType, state, state, make, make, model, model, limit,
			)
			if err != nil {
				return err
			}
			defer rows.Close()

			type dealerOut struct {
				ID      string `json:"id,omitempty"`
				Name    string `json:"name,omitempty"`
				City    string `json:"city,omitempty"`
				State   string `json:"state,omitempty"`
				Zip     string `json:"zip,omitempty"`
				Phone   string `json:"phone,omitempty"`
				Website string `json:"website,omitempty"`
			}
			type listingShape struct {
				Dealer dealerOut `json:"dealer"`
			}

			seen := map[string]bool{}
			dealers := []dealerOut{}
			for rows.Next() {
				var raw string
				if err := rows.Scan(&raw); err != nil {
					return err
				}
				var listing listingShape
				if err := json.Unmarshal([]byte(raw), &listing); err != nil {
					continue
				}
				key := listing.Dealer.ID
				if key == "" {
					key = listing.Dealer.Name + "|" + listing.Dealer.City + "|" + listing.Dealer.State
				}
				if key == "||" || seen[key] {
					continue
				}
				seen[key] = true
				dealers = append(dealers, listing.Dealer)
			}
			if err := rows.Err(); err != nil {
				return err
			}
			out, err := json.Marshal(dealers)
			if err != nil {
				return err
			}
			return printOutputWithFlags(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&state, "state", "", "Dealer state abbreviation")
	cmd.Flags().StringVar(&make, "make", "", "Vehicle make")
	cmd.Flags().StringVar(&model, "model", "", "Vehicle model")
	cmd.Flags().IntVar(&limit, "limit", 500, "Maximum cached listings to inspect")
	return cmd
}

func newHistoryCmd(flags *rootFlags) *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:     "history <vin>",
		Short:   "Show cached listing snapshots by VIN",
		Example: "  marketcheck-inventory-pp-cli history 1GCUDEED0PZ000000 --json",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			db, err := store.OpenWithContext(cmd.Context(), defaultDBPath("marketcheck-inventory-pp-cli"))
			if err != nil {
				return fmt.Errorf("opening local database: %w", err)
			}
			defer db.Close()

			items, err := db.ListingHistory(inventoryResourceType, args[0], limit)
			if err != nil {
				return err
			}
			if len(items) == 0 {
				return notFoundErr(fmt.Errorf("no cached history found for VIN %s; run find first", args[0]))
			}
			out, err := json.Marshal(items)
			if err != nil {
				return err
			}
			return printOutputWithFlags(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 50, "Maximum snapshots to return")
	return cmd
}

type savedWatch struct {
	ID         int       `json:"id"`
	Name       string    `json:"name"`
	Zip        string    `json:"zip,omitempty"`
	Radius     int       `json:"radius,omitempty"`
	State      string    `json:"state,omitempty"`
	Make       string    `json:"make,omitempty"`
	Model      string    `json:"model,omitempty"`
	Trim       string    `json:"trim,omitempty"`
	Year       int       `json:"year,omitempty"`
	PriceRange string    `json:"price_range,omitempty"`
	MilesRange string    `json:"miles_range,omitempty"`
	CarType    string    `json:"car_type,omitempty"`
	Rows       int       `json:"rows,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	LastRunAt  time.Time `json:"last_run_at,omitempty"`
}

func newWatchCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "watch",
		Short: "Manage saved inventory searches",
		RunE:  parentNoSubcommandRunE(flags),
	}
	cmd.AddCommand(newWatchAddCmd(flags))
	cmd.AddCommand(newWatchListCmd(flags))
	cmd.AddCommand(newWatchRunCmd(flags))
	return cmd
}

func newWatchAddCmd(flags *rootFlags) *cobra.Command {
	watch := savedWatch{Make: "Chevrolet", Rows: 25}
	cmd := &cobra.Command{
		Use:     "add",
		Short:   "Save an inventory search",
		Example: "  marketcheck-inventory-pp-cli watch add --zip 07030 --radius 100 --make Chevrolet --model Tahoe --json",
		RunE: func(cmd *cobra.Command, args []string) error {
			watches, err := loadWatches()
			if err != nil {
				return err
			}
			watch.ID = nextWatchID(watches)
			if watch.Name == "" {
				watch.Name = watchName(watch)
			}
			watch.CreatedAt = time.Now().UTC()
			watches = append(watches, watch)
			if err := saveWatches(watches); err != nil {
				return err
			}
			out, err := json.Marshal([]savedWatch{watch})
			if err != nil {
				return err
			}
			return printOutputWithFlags(cmd.OutOrStdout(), out, flags)
		},
	}
	bindWatchFlags(cmd, &watch)
	return cmd
}

func newWatchListCmd(flags *rootFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List saved inventory searches",
		RunE: func(cmd *cobra.Command, args []string) error {
			watches, err := loadWatches()
			if err != nil {
				return err
			}
			out, err := json.Marshal(watches)
			if err != nil {
				return err
			}
			return printOutputWithFlags(cmd.OutOrStdout(), out, flags)
		},
	}
}

func newWatchRunCmd(flags *rootFlags) *cobra.Command {
	var flagApiKey string
	cmd := &cobra.Command{
		Use:     "run [id]",
		Short:   "Run one saved inventory search, or all watches when no id is supplied",
		Example: "  marketcheck-inventory-pp-cli watch run 1 --dry-run --agent",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			watches, err := loadWatches()
			if err != nil {
				return err
			}
			runIndexes := make([]int, 0, len(watches))
			if len(args) == 1 {
				id, err := strconv.Atoi(args[0])
				if err != nil {
					return usageErr(fmt.Errorf("invalid watch id %q", args[0]))
				}
				for i := range watches {
					if watches[i].ID == id {
						runIndexes = append(runIndexes, i)
					}
				}
			} else {
				for i := range watches {
					runIndexes = append(runIndexes, i)
				}
			}
			if len(runIndexes) == 0 {
				return notFoundErr(fmt.Errorf("no saved watches found"))
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			var all []json.RawMessage
			var dryRuns []json.RawMessage
			for _, i := range runIndexes {
				params := watches[i].params()
				if flagApiKey != "" {
					params["api_key"] = flagApiKey
				}
				data, _, err := resolveReadWithStrategy(cmd.Context(), c, flags, "auto", inventoryResourceType, true, "/v2/search/car/active", params, nil, cmd.ErrOrStderr())
				if err != nil {
					return classifyAPIError(err, flags)
				}
				data = extractResponseData(data)
				if cmd.Flags().Changed("dry-run") || flags.dryRun {
					dryRuns = append(dryRuns, data)
					watches[i].LastRunAt = time.Now().UTC()
					continue
				}
				var items []json.RawMessage
				if err := json.Unmarshal(data, &items); err == nil {
					all = append(all, items...)
				}
				watches[i].LastRunAt = time.Now().UTC()
			}
			if err := saveWatches(watches); err != nil {
				return err
			}
			results := any(all)
			if flags.dryRun {
				results = dryRuns
			}
			out, err := json.Marshal(results)
			if err != nil {
				return err
			}
			wrapped, err := wrapWithProvenance(out, DataProvenance{Source: "live"})
			if err != nil {
				return err
			}
			return printOutput(cmd.OutOrStdout(), wrapped, true)
		},
	}
	cmd.Flags().StringVar(&flagApiKey, "api-key", "", "MarketCheck API key.")
	return cmd
}

func bindWatchFlags(cmd *cobra.Command, watch *savedWatch) {
	cmd.Flags().StringVar(&watch.Name, "name", "", "Saved search name")
	cmd.Flags().StringVar(&watch.Zip, "zip", "", "ZIP code used as the search center")
	cmd.Flags().IntVar(&watch.Radius, "radius", 0, "Radius in miles from the ZIP code")
	cmd.Flags().StringVar(&watch.State, "state", "", "Dealer state abbreviation")
	cmd.Flags().StringVar(&watch.Make, "make", watch.Make, "Vehicle make")
	cmd.Flags().StringVar(&watch.Model, "model", "", "Vehicle model")
	cmd.Flags().StringVar(&watch.Trim, "trim", "", "Vehicle trim")
	cmd.Flags().IntVar(&watch.Year, "year", 0, "Model year")
	cmd.Flags().StringVar(&watch.PriceRange, "price-range", "", "Price range in min-max format")
	cmd.Flags().StringVar(&watch.MilesRange, "miles-range", "", "Mileage range in min-max format")
	cmd.Flags().StringVar(&watch.CarType, "car-type", "", "Inventory condition")
	cmd.Flags().IntVar(&watch.Rows, "rows", watch.Rows, "Number of listings to return")
}

func (w savedWatch) params() map[string]string {
	params := map[string]string{}
	if w.Zip != "" {
		params["zip"] = w.Zip
	}
	if w.Radius != 0 {
		params["radius"] = strconv.Itoa(w.Radius)
	}
	if w.State != "" {
		params["state"] = w.State
	}
	if w.Make != "" {
		params["make"] = w.Make
	}
	if w.Model != "" {
		params["model"] = w.Model
	}
	if w.Trim != "" {
		params["trim"] = w.Trim
	}
	if w.Year != 0 {
		params["year"] = strconv.Itoa(w.Year)
	}
	if w.PriceRange != "" {
		params["price_range"] = w.PriceRange
	}
	if w.MilesRange != "" {
		params["miles_range"] = w.MilesRange
	}
	if w.CarType != "" {
		params["car_type"] = w.CarType
	}
	if w.Rows != 0 {
		params["rows"] = strconv.Itoa(w.Rows)
	}
	return params
}

func watchesPath() string {
	return filepath.Join(filepath.Dir(defaultDBPath("marketcheck-inventory-pp-cli")), "watches.json")
}

func loadWatches() ([]savedWatch, error) {
	data, err := os.ReadFile(watchesPath())
	if err != nil {
		if os.IsNotExist(err) {
			return []savedWatch{}, nil
		}
		return nil, err
	}
	var watches []savedWatch
	if err := json.Unmarshal(data, &watches); err != nil {
		return nil, err
	}
	return watches, nil
}

func saveWatches(watches []savedWatch) error {
	path := watchesPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(watches, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func nextWatchID(watches []savedWatch) int {
	next := 1
	for _, watch := range watches {
		if watch.ID >= next {
			next = watch.ID + 1
		}
	}
	return next
}

func watchName(w savedWatch) string {
	parts := []string{}
	for _, part := range []string{w.Make, w.Model, w.Trim, w.Zip, w.State} {
		if part != "" {
			parts = append(parts, part)
		}
	}
	if len(parts) == 0 {
		return "inventory search"
	}
	return strings.Join(parts, " ")
}
