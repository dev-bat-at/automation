package android

import (
	"context"
	"fmt"
	"os"

	"github.com/submit-automation/cli/internal/flutter"
	"github.com/submit-automation/cli/internal/ui"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/androidpublisher/v3"
	"google.golang.org/api/option"
)

// Deploy uploads the AAB to a Play Store testing track (default: closed alpha).
func Deploy(ctx context.Context, proj *flutter.Project, serviceAccountPath, track string) error {
	if track == "" {
		track = "alpha"
	}

	pkg, err := proj.ApplicationID()
	if err != nil {
		return err
	}

	aabPath, err := FindAAB(proj)
	if err != nil {
		return err
	}

	if _, err := os.Stat(serviceAccountPath); err != nil {
		return fmt.Errorf("service account JSON not found: %s", serviceAccountPath)
	}

	ui.PrintStep(fmt.Sprintf("Uploading %s to Play Store track '%s' (%s)...", aabPath, track, pkg))

	data, err := os.ReadFile(serviceAccountPath)
	if err != nil {
		return err
	}
	creds, err := google.CredentialsFromJSON(ctx, data, androidpublisher.AndroidpublisherScope)
	if err != nil {
		return fmt.Errorf("invalid service account: %w", err)
	}

	svc, err := androidpublisher.NewService(ctx, option.WithCredentials(creds))
	if err != nil {
		return err
	}

	edit, err := svc.Edits.Insert(pkg, nil).Do()
	if err != nil {
		return fmt.Errorf("create edit: %w", err)
	}
	editID := edit.Id

	f, err := os.Open(aabPath)
	if err != nil {
		return err
	}
	defer f.Close()

	bundle, err := svc.Edits.Bundles.Upload(pkg, editID).Media(f).Do()
	if err != nil {
		return fmt.Errorf("upload bundle: %w", err)
	}
	ui.PrintOK(fmt.Sprintf("Uploaded bundle version %d", bundle.VersionCode))

	notes := ui.Ask("Release notes (optional)")
	trackRelease := &androidpublisher.TrackRelease{
		Name:         fmt.Sprintf("Release %d", bundle.VersionCode),
		Status:       "completed",
		VersionCodes: []int64{bundle.VersionCode},
	}
	if notes != "" {
		trackRelease.ReleaseNotes = []*androidpublisher.LocalizedText{
			{Language: "en-US", Text: notes},
		}
	}

	_, err = svc.Edits.Tracks.Update(pkg, editID, track, &androidpublisher.Track{
		Releases: []*androidpublisher.TrackRelease{trackRelease},
	}).Do()
	if err != nil {
		return fmt.Errorf("assign track: %w", err)
	}

	_, err = svc.Edits.Commit(pkg, editID).ChangesNotSentForReview(false).Do()
	if err != nil {
		return fmt.Errorf("commit edit: %w", err)
	}

	ui.PrintOK(fmt.Sprintf("Deployed to '%s' track. Review in Play Console.", track))
	return nil
}
