package parser

import "testing"

func TestExtractJSONLDReturnsMatchingTargetType(t *testing.T) {
	html := `
	<html>
		<head>
			<script type="application/json">{"ignored":true}</script>
			<script type="application/ld+json">
				{"@context":"https://schema.org","@type":"BreadcrumbList"}
			</script>
			<script type="application/ld+json">
				{"@context":"https://schema.org","@graph":[{"@type":"Thing"},{"@type":"Product","name":"Milk"}]}
			</script>
		</head>
	</html>`

	selection, err := ParseSelection(html)
	if err != nil {
		t.Fatalf("ParseSelection() unexpected error: %v", err)
	}

	got := ExtractJSONLD(selection, "Product")
	want := `{"@context":"https://schema.org","@graph":[{"@type":"Thing"},{"@type":"Product","name":"Milk"}]}`

	if got != want {
		t.Fatalf("ExtractJSONLD() = %q, want %q", got, want)
	}
}

func TestExtractJSONLDReturnsFirstJSONLDBlockWhenTargetTypeEmpty(t *testing.T) {
	html := `
	<html>
		<head>
			<script type="application/ld+json">
				{"@context":"https://schema.org","@type":"https://schema.org/Product","name":"Bread"}
			</script>
			<script type="application/ld+json">
				{"@context":"https://schema.org","@type":"Recipe"}
			</script>
		</head>
	</html>`

	selection, err := ParseSelection(html)
	if err != nil {
		t.Fatalf("ParseSelection() unexpected error: %v", err)
	}

	got := ExtractJSONLD(selection, "")
	want := `{"@context":"https://schema.org","@type":"https://schema.org/Product","name":"Bread"}`

	if got != want {
		t.Fatalf("ExtractJSONLD() = %q, want %q", got, want)
	}
}
