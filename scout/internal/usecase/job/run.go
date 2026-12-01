package job

import (
	"context"

	"github.com/Soless1/SoundScout/scout/internal/entity"
)

func (s *jobService) run(ctx context.Context, id int64) {
	job, err := s.jobRepository.GetJob(ctx, id)
	if err != nil {
		s.finish(id, err)
		return
	}
	s.runtime.Emit(ctx, id, 0, "job_started", "job", "", nil)
	runner := s.topSearch
	if job.CrawlMode == entity.CrawlGraph {
		runner = s.graphSearch
	}
	s.finish(id, runner.Run(ctx, job))
}
