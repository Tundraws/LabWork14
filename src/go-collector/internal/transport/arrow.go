package transport

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/Tundraws/LabWork14/src/go-collector/internal/climate"
	"github.com/apache/arrow/go/v17/arrow"
	"github.com/apache/arrow/go/v17/arrow/array"
	"github.com/apache/arrow/go/v17/arrow/ipc"
	"github.com/apache/arrow/go/v17/arrow/memory"
)

type ArrowWriter struct {
	path string
}

func NewArrowWriter(path string) ArrowWriter {
	return ArrowWriter{path: path}
}

func (w ArrowWriter) Write(_ context.Context, items []climate.WindowAggregate) error {
	if len(items) == 0 {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(w.path), 0o755); err != nil {
		return fmt.Errorf("create arrow directory: %w", err)
	}
	file, err := os.Create(w.path)
	if err != nil {
		return fmt.Errorf("create arrow file: %w", err)
	}
	defer file.Close()
	return WriteArrowStream(file, items)
}

func WriteArrowStream(output io.Writer, items []climate.WindowAggregate) error {
	if len(items) == 0 {
		return nil
	}
	record, schema, release := buildRecord(items)
	defer release()
	writer := ipc.NewWriter(output, ipc.WithSchema(schema))
	defer writer.Close()
	if err := writer.Write(record); err != nil {
		return fmt.Errorf("write arrow stream: %w", err)
	}
	return nil
}

func buildRecord(items []climate.WindowAggregate) (arrow.Record, *arrow.Schema, func()) {
	pool := memory.NewGoAllocator()
	schema := arrow.NewSchema([]arrow.Field{
		{Name: "shard_id", Type: arrow.PrimitiveTypes.Int64},
		{Name: "window_start", Type: arrow.BinaryTypes.String},
		{Name: "window_end", Type: arrow.BinaryTypes.String},
		{Name: "count", Type: arrow.PrimitiveTypes.Int64},
		{Name: "average_temperature", Type: arrow.PrimitiveTypes.Float64},
		{Name: "min_temperature", Type: arrow.PrimitiveTypes.Float64},
		{Name: "max_temperature", Type: arrow.PrimitiveTypes.Float64},
		{Name: "average_cloud_score", Type: arrow.PrimitiveTypes.Float64},
		{Name: "source", Type: arrow.BinaryTypes.String},
		{Name: "collector_id", Type: arrow.BinaryTypes.String},
	}, nil)
	builder := array.NewRecordBuilder(pool, schema)
	for _, item := range items {
		builder.Field(0).(*array.Int64Builder).Append(int64(item.ShardID))
		builder.Field(1).(*array.StringBuilder).Append(item.WindowStart.Format("2006-01-02T15:04:05Z07:00"))
		builder.Field(2).(*array.StringBuilder).Append(item.WindowEnd.Format("2006-01-02T15:04:05Z07:00"))
		builder.Field(3).(*array.Int64Builder).Append(int64(item.Count))
		builder.Field(4).(*array.Float64Builder).Append(item.AverageTemp)
		builder.Field(5).(*array.Float64Builder).Append(item.MinTemp)
		builder.Field(6).(*array.Float64Builder).Append(item.MaxTemp)
		builder.Field(7).(*array.Float64Builder).Append(item.AverageCloud)
		builder.Field(8).(*array.StringBuilder).Append(item.Source)
		builder.Field(9).(*array.StringBuilder).Append(item.CollectorID)
	}
	record := builder.NewRecord()
	return record, schema, func() {
		record.Release()
		builder.Release()
	}
}
