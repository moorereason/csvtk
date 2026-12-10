package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestMutate3(t *testing.T) {
	cases := []struct {
		expect   string
		noHeader bool
		opts     mutate3Opts
		tabs     bool
	}{
		// Strings
		{
			opts: mutate3Opts{
				ExprStr: ` $first_name + " " + $last_name `,
				Files:   []string{"../../testdata/names.csv"},
				Name:    "full_name",
			},
			expect: `id,first_name,last_name,username,full_name
11,Rob,Pike,rob,Rob Pike
2,Ken,Thompson,ken,Ken Thompson
4,Robert,Griesemer,gri,Robert Griesemer
1,Robert,Thompson,abc,Robert Thompson
NA,Robert,Abel,123,Robert Abel
`,
		},

		// Constants
		{
			tabs:     true,
			noHeader: true,
			opts: mutate3Opts{
				ExprStr: ` "abc" `,
				Files:   []string{"../../testdata/digitals.tsv"},
			},
			expect: `4	5	6	abc
1	2	3	abc
7	8	0	abc
8	1,000	4	abc
`,
		},

		// Math
		{
			tabs:     true,
			noHeader: true,
			opts: mutate3Opts{
				ExprStr:      ` $1 + $3 `,
				Files:        []string{"../../testdata/digitals.tsv"},
				DecimalWidth: 0,
			},
			expect: `4	5	6	10
1	2	3	4
7	8	0	7
8	1,000	4	12
`,
		},

		// Bool
		{
			tabs:     true,
			noHeader: true,
			opts: mutate3Opts{
				ExprStr: ` $1 > 5 `,
				Files:   []string{"../../testdata/digitals.tsv"},
			},
			expect: `4	5	6	false
1	2	3	false
7	8	0	true
8	1,000	4	true
`,
		},

		// Ternary
		{
			tabs:     true,
			noHeader: true,
			opts: mutate3Opts{
				ExprStr: `$1 > 5 ? "big" : "small"`,
				Files:   []string{"../../testdata/digitals.tsv"},
			},
			expect: `4	5	6	small
1	2	3	small
7	8	0	big
8	1,000	4	big
`,
		},

		// Null coalescence
		{
			opts: mutate3Opts{
				ExprStr: `$one ?? $two`,
				Files:   []string{"../../testdata/null_coalescence.csv"},
				Name:    "three",
			},
			expect: `one,two,three
a1,a2,a1
,b2,b2
a2,,a2
`,
		},

		// Position: --at 1
		{
			opts: mutate3Opts{
				ExprStr:      `$a+$c`,
				Files:        []string{"../../testdata/positions.csv"},
				Name:         "x",
				DecimalWidth: 0,
				At:           1,
			},
			expect: `x,a,b,c
4,1,2,3
`,
		},

		// Position: --at 3
		{
			opts: mutate3Opts{
				ExprStr:      `$a+$c`,
				Files:        []string{"../../testdata/positions.csv"},
				Name:         "x",
				DecimalWidth: 0,
				At:           3,
			},
			expect: `a,b,x,c
1,2,4,3
`,
		},

		// Position: --after a
		{
			opts: mutate3Opts{
				ExprStr:      `$a+$c`,
				Files:        []string{"../../testdata/positions.csv"},
				Name:         "x",
				DecimalWidth: 0,
				After:        "a",
			},
			expect: `a,x,b,c
1,4,2,3
`,
		},

		// Position: --before c
		{
			opts: mutate3Opts{
				ExprStr:      `$a+$c`,
				Files:        []string{"../../testdata/positions.csv"},
				Name:         "x",
				DecimalWidth: 0,
				Before:       "c",
			},
			expect: `a,b,x,c
1,2,4,3
`,
		},

		// Date math
		{
			opts: mutate3Opts{
				ExprStr: `(date(${Out}) - date($In)).Hours() | int()`,
				Files:   []string{"../../testdata/datesub.csv"},
				Name:    "Hours",
			},
			expect: `ID,Name,In,Out,Hours
1,Tom,2023-08-25 11:24:00,2023-08-27 08:33:02,45
2,Sally,2023-08-25 11:28:00,2023-08-26 14:17:35,26
3,Alf,2023-08-26 11:29:00,2023-08-29 20:43:00,81
`,
		},

		// len
		{
			opts: mutate3Opts{
				ExprStr: `len($SD)`,
				Files:   []string{"../../testdata/mutate3len.csv"},
				Name:    "Len",
			},
			expect: `SD,Len
沈伟,2
`,
		},

		// ulen
		{
			opts: mutate3Opts{
				ExprStr: `ulen($SD)`,
				Files:   []string{"../../testdata/mutate3len.csv"},
				Name:    "Len",
			},
			expect: `SD,Len
沈伟,4
`,
		},
	}

	for _, c := range cases {
		f, err := os.CreateTemp("", "outfile")
		if err != nil {
			t.Fatalf("failed to open temp file: %s\n", err)
		}
		defer os.Remove(f.Name())

		config := Config{
			CommentChar:  '#',
			Delimiter:    ',',
			NoHeaderRow:  c.noHeader,
			NumCPUs:      runtime.NumCPU(),
			OutDelimiter: ',',
			OutFile:      f.Name(),
			Tabs:         c.tabs,
		}

		doMutate3(config, c.opts)

		output, err := os.ReadFile(f.Name())
		if err != nil {
			t.Fatalf("failed to read temp file %q: %s\n", f.Name(), err)
		}

		if string(output) != c.expect {
			t.Errorf("test failed:\noptions:\n\t%#v\nwant:\n\t%q\ngot:\n\t%q\n", c.opts, c.expect, output)
		}
	}
}

const benchMutate3Rows = 2000

func writeBenchCSV(b *testing.B, dir, name, content string) string {
	b.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		b.Fatalf("failed to write benchmark fixture %s: %v", path, err)
	}
	return path
}

func runMutate3Bench(b *testing.B, inputFile string, noHeader bool, opts mutate3Opts) {
	b.Helper()
	outFile := filepath.Join(b.TempDir(), "out.csv")
	opts.Files = []string{inputFile}
	config := Config{
		CommentChar:  '#',
		Delimiter:    ',',
		NoHeaderRow:  noHeader,
		NumCPUs:      runtime.NumCPU(),
		OutDelimiter: ',',
		OutFile:      outFile,
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		doMutate3(config, opts)
	}
}

func generateNumericCSV(rows int) string {
	var sb strings.Builder
	sb.WriteString("a,b,c,d,e,f,g,h,i,j\n")
	for r := 0; r < rows; r++ {
		fmt.Fprintf(&sb, "%d,%d,%d,%d,%d,%d,%d,%d,%d,%d\n",
			r+1, r*2+1, r%17, r%31, r+10, r+20, r+30, r+40, r+50, r+60)
	}
	return sb.String()
}

func BenchmarkMutate3NumericByName(b *testing.B) {
	inFile := writeBenchCSV(b, b.TempDir(), "numeric_name.csv", generateNumericCSV(benchMutate3Rows))
	runMutate3Bench(b, inFile, false, mutate3Opts{
		ExprStr:      `$a + $b * 2`,
		Name:         "res",
		DecimalWidth: 2,
	})
}

func BenchmarkMutate3NumericByIndex(b *testing.B) {
	inFile := writeBenchCSV(b, b.TempDir(), "numeric_index.csv", generateNumericCSV(benchMutate3Rows))
	runMutate3Bench(b, inFile, false, mutate3Opts{
		ExprStr:      `$1 + $2`,
		Name:         "res",
		DecimalWidth: 2,
	})
}

func BenchmarkMutate3DuplicateRefs(b *testing.B) {
	inFile := writeBenchCSV(b, b.TempDir(), "duplicate_refs.csv", generateNumericCSV(benchMutate3Rows))
	runMutate3Bench(b, inFile, false, mutate3Opts{
		ExprStr:      `$1 + $1 * $1`,
		Name:         "res",
		DecimalWidth: 2,
	})
}

func BenchmarkMutate3NullCoalescence(b *testing.B) {
	var sb strings.Builder
	sb.WriteString("a,b,c,d\n")
	for r := 0; r < benchMutate3Rows; r++ {
		if r%2 == 0 {
			fmt.Fprintf(&sb, ",%d,x%d,y%d\n", r+1, r, r)
		} else {
			fmt.Fprintf(&sb, "%d,,x%d,y%d\n", r+1, r, r)
		}
	}
	inFile := writeBenchCSV(b, b.TempDir(), "null_coalescence.csv", sb.String())
	runMutate3Bench(b, inFile, false, mutate3Opts{
		ExprStr:      `$a ?? $b`,
		Name:         "res",
		DecimalWidth: 2,
	})
}

func BenchmarkMutate3ConstantWideCSV(b *testing.B) {
	var sb strings.Builder
	sb.WriteString("c1,c2,c3,c4,c5,c6,c7,c8,c9,c10,c11,c12,c13,c14,c15,c16,c17,c18,c19,c20\n")
	for r := 0; r < benchMutate3Rows; r++ {
		var mixed string
		switch r % 3 {
		case 0:
			mixed = fmt.Sprintf("%d", r)
		case 1:
			mixed = fmt.Sprintf("str_%d", r)
		default:
			mixed = ""
		}
		fmt.Fprintf(&sb, "%s,%d,v%d,%d,%d,s%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d\n",
			mixed, r, r, r+1, r+2, r, r+3, r+4, r+5, r+6, r+7, r+8, r+9, r+10, r+11, r+12, r+13, r+14, r+15, r+16)
	}
	inFile := writeBenchCSV(b, b.TempDir(), "wide_const.csv", sb.String())
	runMutate3Bench(b, inFile, false, mutate3Opts{
		ExprStr: `"const"`,
		Name:    "tag",
	})
}

func BenchmarkMutate3StringConcat(b *testing.B) {
	var sb strings.Builder
	sb.WriteString("id,first,last,dept\n")
	for r := 0; r < benchMutate3Rows; r++ {
		fmt.Fprintf(&sb, "%d,First%d,Last%d,Dept%d\n", r+1, r, r, r%10)
	}
	inFile := writeBenchCSV(b, b.TempDir(), "strings.csv", sb.String())
	runMutate3Bench(b, inFile, false, mutate3Opts{
		ExprStr: `$first + " " + $last`,
		Name:    "full_name",
	})
}

func BenchmarkMutate3PositionalInsertion(b *testing.B) {
	inFile := writeBenchCSV(b, b.TempDir(), "positional.csv", generateNumericCSV(benchMutate3Rows))

	b.Run("At", func(b *testing.B) {
		runMutate3Bench(b, inFile, false, mutate3Opts{
			ExprStr:      `$a + $b * 2`,
			Name:         "res",
			DecimalWidth: 2,
			At:           1,
		})
	})

	b.Run("After", func(b *testing.B) {
		runMutate3Bench(b, inFile, false, mutate3Opts{
			ExprStr:      `$a + $b * 2`,
			Name:         "res",
			DecimalWidth: 2,
			After:        "a",
		})
	})

	b.Run("Before", func(b *testing.B) {
		runMutate3Bench(b, inFile, false, mutate3Opts{
			ExprStr:      `$a + $b * 2`,
			Name:         "res",
			DecimalWidth: 2,
			Before:       "b",
		})
	})
}
