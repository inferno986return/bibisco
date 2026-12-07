package platform

import "testing"

func TestNormalizeUserPathForLinuxWSL(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{
			in:   `C:\Users\mis\OneDrive\Pictures\Documents\GitHub\The-Nightmare-School---Overleaf`,
			want: `/mnt/c/Users/mis/OneDrive/Pictures/Documents/GitHub/The-Nightmare-School---Overleaf`,
		},
		{
			in:   `"C:\Users\mis\OneDrive\Pictures\Documents\GitHub\The-Nightmare-School---Overleaf/nightmare-school.scriv"`,
			want: `/mnt/c/Users/mis/OneDrive/Pictures/Documents/GitHub/The-Nightmare-School---Overleaf/nightmare-school.scriv`,
		},
		{
			in:   `D:/Novels/My Book.docx`,
			want: `/mnt/d/Novels/My Book.docx`,
		},
		{
			in:   `\\wsl.localhost\Ubuntu\home\hal\novel.scriv`,
			want: `/home/hal/novel.scriv`,
		},
		{
			in:   `/mnt/c/Users/mis/novel.scriv`,
			want: `/mnt/c/Users/mis/novel.scriv`,
		},
	}

	for _, tc := range cases {
		got := normalizeUserPathForOS(tc.in, "linux")
		if got != tc.want {
			t.Errorf("normalizeUserPathForOS(%q, linux) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
