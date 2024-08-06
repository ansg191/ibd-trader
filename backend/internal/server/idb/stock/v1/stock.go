package stock

import (
	"context"
	"fmt"
	"log/slog"

	pb "github.com/ansg191/ibd-trader-backend/api/gen/idb/stock/v1"
	"github.com/ansg191/ibd-trader-backend/internal/database"
	"github.com/ansg191/ibd-trader-backend/internal/leader/manager/ibd/scrape"
	"github.com/ansg191/ibd-trader-backend/internal/redis/taskqueue"

	"cloud.google.com/go/longrunning/autogen/longrunningpb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const ScrapeOperationPrefix = "scrape"

type Server struct {
	pb.UnimplementedStockServiceServer

	db    database.StockStore
	queue taskqueue.TaskQueue[scrape.TaskInfo]
}

func New(db database.StockStore, queue taskqueue.TaskQueue[scrape.TaskInfo]) *Server {
	return &Server{db: db, queue: queue}
}

func (s *Server) CreateStock(ctx context.Context, request *pb.CreateStockRequest) (*pb.CreateStockResponse, error) {
	task, err := s.queue.Enqueue(ctx, scrape.TaskInfo{Symbol: request.Symbol})
	if err != nil {
		slog.ErrorContext(ctx, "failed to enqueue task", "err", err)
		return nil, status.New(codes.Internal, "failed to enqueue task").Err()
	}
	op := &longrunningpb.Operation{
		Name:     fmt.Sprintf("%s/%s", ScrapeOperationPrefix, task.ID.String()),
		Metadata: new(anypb.Any),
		Done:     false,
		Result:   nil,
	}
	err = op.Metadata.MarshalFrom(&pb.StockScrapeOperationMetadata{
		Symbol:    request.Symbol,
		StartTime: timestamppb.New(task.ID.Timestamp()),
	})
	if err != nil {
		slog.ErrorContext(ctx, "failed to marshal metadata", "err", err)
		return nil, status.New(codes.Internal, "failed to marshal metadata").Err()
	}
	return &pb.CreateStockResponse{Operation: op}, nil
}

func (s *Server) GetStock(ctx context.Context, request *pb.GetStockRequest) (*pb.GetStockResponse, error) {
	//TODO implement me
	panic("implement me")
}

func (s *Server) ListStocks(ctx context.Context, request *pb.ListStocksRequest) (*pb.ListStocksResponse, error) {
	//TODO implement me
	panic("implement me")
}
