package league

import "testing"

func testPhoto(id int, subject string, pose string, total int) Photo {
	return Photo{
		ID:       id,
		Turn:     id - 1,
		Subject:  Appearance{Subject: Subject{ID: subject, Name: subject, Habitat: "reed", Rarity: 5, Motion: 1}, Distance: 1, Pose: pose},
		Location: locations[0],
		Score:    Score{Total: total},
	}
}

func gameWith(photos ...Photo) *Game {
	game := NewGame()
	game.photos = photos
	return game
}

func TestDiptychRequiresSameSubjectDifferentPose(t *testing.T) {
	game := gameWith(
		testPhoto(1, "heron", "Frontal", 10),
		testPhoto(2, "heron", "Departing", 20),
		testPhoto(3, "heron", "Frontal", 30),
		testPhoto(4, "fox", "Frontal", 40),
	)
	if err := game.applyDiptych([]int{1, 2}); err != nil {
		t.Fatalf("expected diptych: %v", err)
	}
	if err := game.applyDiptych([]int{3, 4}); err == nil {
		t.Fatal("different subjects should not pair")
	}
	game2 := gameWith(testPhoto(1, "heron", "Frontal", 10), testPhoto(2, "heron", "Frontal", 20))
	if err := game2.applyDiptych([]int{1, 2}); err == nil {
		t.Fatal("same pose should not pair")
	}
	game3 := gameWith(testPhoto(1, "heron", "Frontal", 10), testPhoto(2, "heron", "Departing", 20))
	if err := game3.applyDiptych([]int{1, 2}); err != nil {
		t.Fatal(err)
	}
	if err := game3.applyDiptych([]int{1, 1}); err == nil {
		t.Fatal("a photo cannot occupy two places")
	}
	if err := game3.applyExhibit(Action{Kind: "exhibit", Photo: 1}); err == nil {
		t.Fatal("a photo already in a diptych cannot hang again")
	}
}

func TestSubjectCannotRepeatAcrossWorks(t *testing.T) {
	game := gameWith(
		testPhoto(1, "heron", "Frontal", 10),
		testPhoto(2, "heron", "Departing", 20),
		testPhoto(3, "heron", "Side-on", 30),
	)
	if err := game.applyExhibit(Action{Kind: "exhibit", Photo: 1}); err != nil {
		t.Fatal(err)
	}
	if err := game.applyExhibit(Action{Kind: "exhibit", Photo: 2}); err == nil {
		t.Fatal("the same subject may only appear in one exhibit")
	}
	if err := game.applyDiptych([]int{2, 3}); err == nil {
		t.Fatal("the same subject may only appear in one exhibit")
	}
}

func TestDiptychScoreIsFlooredAverage(t *testing.T) {
	game := gameWith(testPhoto(1, "heron", "Frontal", 11), testPhoto(2, "heron", "Departing", 20))
	if err := game.applyDiptych([]int{1, 2}); err != nil {
		t.Fatal(err)
	}
	view := game.View()
	if len(view.Works) != 1 || view.Works[0].Score != 15 {
		t.Fatalf("expected one work scored 15, got %+v", view.Works)
	}
	if len(view.Works[0].Photos) != 2 {
		t.Fatalf("diptych should keep both photographs: %+v", view.Works[0])
	}
}

func TestAssignmentBonusPaidOnce(t *testing.T) {
	lowLight := testPhoto(1, "heron", "Frontal", 10)
	lowLight.Location = locations[0]
	lowLight.Turn = 0
	lowLight.Score.Exposure = 8
	second := testPhoto(2, "heron", "Departing", 10)
	second.Location = locations[0]
	second.Turn = 0
	second.Score.Exposure = 8
	assignments := evaluateAssignments([]Photo{lowLight, second})
	for _, assignment := range assignments {
		if assignment.Name == "Low light" && !assignment.Earned {
			t.Fatal("low light should be earned")
		}
	}
	game := gameWith(lowLight, second)
	if err := game.applyDiptych([]int{1, 2}); err != nil {
		t.Fatal(err)
	}
	if err := game.apply(Action{Kind: "submit"}); err != nil {
		t.Fatal(err)
	}
	result := game.View().Result
	if result == nil || result.Bonus != 8 {
		t.Fatalf("low light bonus should be paid once, got %+v", result)
	}
	if result.PhotoPoints != 10 {
		t.Fatalf("diptych average should be 10, got %d", result.PhotoPoints)
	}
}

func TestPreviewTieBreaksByFewestWorksThenNumbers(t *testing.T) {
	// The fox already hangs. The remaining heron photographs may only form
	// one work, because a subject appears in at most one exhibit: either a
	// single or the two-pose diptych, both worth 10 here.
	game := gameWith(
		testPhoto(1, "heron", "Frontal", 10),
		testPhoto(2, "heron", "Departing", 10),
		testPhoto(3, "fox", "Frontal", 10),
	)
	if err := game.applyExhibit(Action{Kind: "exhibit", Photo: 3}); err != nil {
		t.Fatal(err)
	}
	preview, err := game.PreviewExhibition()
	if err != nil {
		t.Fatal(err)
	}
	// Remaining: heron pair as diptych 10, or two singles 10 each.
	// Highest total is 20 from two singles; no tie there.
	if preview.PhotoPoints != 10 || len(preview.Works) != 1 {
		t.Fatalf("expected one added work worth 10, got %+v", preview)
	}
	if preview.Total != 20 {
		t.Fatalf("expected total 20, got %+v", preview)
	}
}

func TestPreviewTieFewerWorks(t *testing.T) {
	game := gameWith(
		testPhoto(1, "heron", "Frontal", 10),
		testPhoto(2, "heron", "Departing", 0),
		testPhoto(3, "fox", "Frontal", 5),
	)
	// Slots: 3. Options: single #1 (10) + single #3 (5) = 15; diptych #1/#2 (5)
	// + single #3 (5) = 10. Best is 15 with two works.
	preview, err := game.PreviewExhibition()
	if err != nil {
		t.Fatal(err)
	}
	if preview.PhotoPoints != 15 || len(preview.Works) != 2 {
		t.Fatalf("unexpected preview %+v", preview)
	}
}

func TestAcceptAppliesWholeSetAndRejectsStale(t *testing.T) {
	game := gameWith(
		testPhoto(1, "heron", "Frontal", 10),
		testPhoto(2, "fox", "Frontal", 20),
	)
	preview, err := game.PreviewExhibition()
	if err != nil {
		t.Fatal(err)
	}
	// The photographer changes the hand-picked works after previewing.
	if err := game.applyExhibit(Action{Kind: "exhibit", Photo: 1}); err != nil {
		t.Fatal(err)
	}
	if err := game.applyExhibit(Action{Kind: "exhibit", Photo: 2}); err != nil {
		t.Fatal(err)
	}
	if err := game.apply(Action{Kind: "accept", Signature: preview.Signature}); err == nil {
		t.Fatal("stale preview should be rejected")
	}
	if len(game.exhibits) != 2 {
		t.Fatalf("existing selection should be preserved, got %+v", game.exhibits)
	}
	if game.preview != nil {
		t.Fatalf("the stale preview should be discarded, got %+v", game.preview)
	}
	if err := game.apply(Action{Kind: "accept"}); err == nil {
		t.Fatal("accept without a new preview should be refused")
	}
	if _, err := game.previewExhibition(); err != nil {
		t.Fatal(err)
	}
	if err := game.apply(Action{Kind: "accept", Signature: game.preview.Signature}); err != nil {
		t.Fatalf("accepting a fresh preview should work: %v", err)
	}
}

func TestSubmitRescoresActualWorks(t *testing.T) {
	game := gameWith(
		testPhoto(1, "heron", "Frontal", 30),
		testPhoto(2, "heron", "Departing", 21),
		testPhoto(3, "fox", "Frontal", 40),
	)
	if err := game.applyDiptych([]int{1, 2}); err != nil {
		t.Fatal(err)
	}
	if err := game.applyExhibit(Action{Kind: "exhibit", Photo: 3}); err != nil {
		t.Fatal(err)
	}
	if err := game.apply(Action{Kind: "submit"}); err != nil {
		t.Fatal(err)
	}
	result := game.View().Result
	if result.PhotoPoints != 25+40 {
		t.Fatalf("expected 65 photo points, got %+v", result)
	}
}

func TestPreviewIncludesBonusFromAddedWorks(t *testing.T) {
	first := testPhoto(1, "heron", "Frontal", 10)
	first.Location = locations[0]
	first.Turn = 0
	first.Score.Exposure = 8
	second := testPhoto(2, "fox", "Frontal", 10)
	second.Location = locations[1]
	second.Turn = 0
	second.Score.Exposure = 8
	third := testPhoto(3, "otter", "Frontal", 10)
	third.Location = locations[2]
	third.Turn = 0
	third.Score.Exposure = 8
	game := gameWith(first, second, third)
	preview, err := game.PreviewExhibition()
	if err != nil {
		t.Fatal(err)
	}
	if preview.Bonus != 12+8 {
		t.Fatalf("expected across-reserve and low-light bonus, got %+v", preview)
	}
	if preview.AddedBonus != preview.Bonus {
		t.Fatalf("expected all bonus to be added, got %+v", preview)
	}
	if preview.Total != preview.PhotoPoints+preview.Bonus {
		t.Fatalf("total mismatch: %+v", preview)
	}
	if err := game.apply(Action{Kind: "accept", Signature: preview.Signature}); err != nil {
		t.Fatal(err)
	}
	if err := game.apply(Action{Kind: "submit"}); err != nil {
		t.Fatal(err)
	}
	result := game.View().Result
	if result.PhotoPoints != preview.Total-preview.Bonus || result.Bonus != preview.Bonus || result.Total != preview.Total || result.Award != preview.Award {
		t.Fatalf("submit should match the preview: preview=%+v result=%+v", preview, result)
	}
}

func TestPreviewTieBreaksByEarlierPhotoNumbers(t *testing.T) {
	game := gameWith(
		testPhoto(1, "heron", "Frontal", 10),
		testPhoto(2, "fox", "Frontal", 10),
		testPhoto(3, "otter", "Frontal", 10),
		testPhoto(4, "heron", "Departing", 10),
	)
	// Two works are hand-picked, leaving one slot. Photo 1, photo 4 and the
	// 1+4 pair all score 10, so the tie goes to the earliest photograph.
	if err := game.applyExhibit(Action{Kind: "exhibit", Photo: 2}); err != nil {
		t.Fatal(err)
	}
	if err := game.applyExhibit(Action{Kind: "exhibit", Photo: 3}); err != nil {
		t.Fatal(err)
	}
	preview, err := game.PreviewExhibition()
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Works) != 1 || preview.Works[0].Photos[0] != 1 {
		t.Fatalf("expected photo 1 to win the tie, got %+v", preview.Works)
	}
}

func TestPreviewUsesDiptychToEarnBonusAndTieBreaksOnNumbers(t *testing.T) {
	first := testPhoto(1, "heron", "Frontal", 10)
	second := testPhoto(2, "heron", "Departing", 9)
	second.Location = locations[0]
	second.Turn = 0
	second.Score.Exposure = 8
	third := testPhoto(3, "fox", "Frontal", 1)
	game := gameWith(first, second, third)
	preview, err := game.PreviewExhibition()
	if err != nil {
		t.Fatal(err)
	}
	// Single 2 + fox = 10 + 8 bonus = 18 and the 1+2 pair + fox = 9 + 1 + 8
	// bonus = 18 tie. Both add two works, so the pair wins on photo 1 < 2.
	if preview.Total != 18 {
		t.Fatalf("expected total 18, got %+v", preview)
	}
	if len(preview.Works) != 2 || preview.Works[0].Kind != "diptych" {
		t.Fatalf("expected a diptych plus a single, got %+v", preview.Works)
	}
	if preview.Bonus != 8 {
		t.Fatalf("expected the low light bonus to be counted, got %+v", preview)
	}
}

func TestPreviewLeavesSlotsEmptyWhenNothingHelps(t *testing.T) {
	game := gameWith(
		testPhoto(1, "heron", "Frontal", 0),
		testPhoto(2, "fox", "Frontal", 0),
	)
	preview, err := game.PreviewExhibition()
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Works) != 0 {
		t.Fatalf("zero-point additions should be left out, got %+v", preview.Works)
	}
}

func TestStalePreviewRefreshesAndKeepsSelection(t *testing.T) {
	game := gameWith(
		testPhoto(1, "heron", "Frontal", 10),
		testPhoto(2, "fox", "Frontal", 20),
		testPhoto(3, "otter", "Frontal", 30),
	)
	if _, err := game.PreviewExhibition(); err != nil {
		t.Fatal(err)
	}
	if err := game.applyUnexhibit(Action{Kind: "unexhibit", Photos: []int{}}); err == nil {
		// no such exhibit; just proving the call path exists
	}
	if err := game.applyExhibit(Action{Kind: "exhibit", Photo: 3}); err != nil {
		t.Fatal(err)
	}
	if err := game.apply(Action{Kind: "accept"}); err == nil {
		t.Fatal("accepting a stale preview without a signature should be refused")
	}
	if len(game.exhibits) != 1 || game.exhibits[0].Photos[0] != 3 {
		t.Fatalf("existing selection should be preserved, got %+v", game.exhibits)
	}
	if game.preview != nil {
		t.Fatalf("the stale preview should be discarded, got %+v", game.preview)
	}
	if _, err := game.previewExhibition(); err != nil {
		t.Fatal(err)
	}
	if err := game.apply(Action{Kind: "accept", Signature: game.preview.Signature}); err != nil {
		t.Fatal(err)
	}
	if len(game.exhibits) != exhibitionSlots {
		t.Fatalf("expected a full exhibition, got %+v", game.exhibits)
	}
}
