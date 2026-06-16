package source

import "testing"

func TestParseGolangCafe(t *testing.T) {
	html := []byte(`
		<html><body>
			<article>
				<div>Remote</div>
				<a href="/jobs/Relai-Senior-Go-Developer-abc123">Senior Go Developer</a>
				<div>Relai</div>
				<div>€60000 - €85000</div>
				<div>Remote - Europe</div>
				<div>19 November 2025</div>
				<a href="/jobs/Relai-Senior-Go-Developer-abc123">Apply Now</a>
			</article>
		</body></html>
	`)

	jobs, err := ParseGolangCafe(html, "https://golang.cafe/locations/remote")
	if err != nil {
		t.Fatalf("ParseGolangCafe() error = %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("len(jobs) = %d, want 1", len(jobs))
	}
	job := jobs[0]
	if job.Title != "Senior Go Developer" {
		t.Fatalf("Title = %q", job.Title)
	}
	if job.Company != "Relai" {
		t.Fatalf("Company = %q", job.Company)
	}
	if job.SalaryMin == nil || *job.SalaryMin != 60000 {
		t.Fatalf("SalaryMin = %v", job.SalaryMin)
	}
	if job.SalaryCurrency != "EUR" {
		t.Fatalf("SalaryCurrency = %q", job.SalaryCurrency)
	}
	if !job.Remote {
		t.Fatal("expected remote job")
	}
}
