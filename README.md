# gradeavg

Compute weighted grade averages from CSV score tables. Weights are read from a JSON object keyed by score column name.

```sh
go run . grades.csv --weights weights.json
```

The CSV header must start with `student`; the remaining columns are score subjects. Each row is a student name followed by numeric scores. Output is a CSV table sorted by student name.

Weights must be non-negative and sum to a positive value.
