/*
Copyright paskal.maksim@gmail.com
Licensed under the Apache License, Version 2.0 (the "License")
you may not use this file except in compliance with the License.
You may obtain a copy of the License at
http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/maksim-paskal/k8s-supervisord/internal"
	"github.com/maksim-paskal/k8s-supervisord/pkg/manager"

	"go.yaml.in/yaml/v3"
)

func main() {
	verbose := flag.Bool("verbose", false, "Enable verbose logging")
	config := flag.String("config", "", "Path to the YAML configuration file")
	gracefulShutdown := flag.Duration("graceful-shutdown", 5*time.Second, "Graceful shutdown duration")

	// For single thread execution
	// example k8s-supervisord --thread.name=default -- echo "Hello, World!"
	defaltThread := manager.NewThread()
	flag.StringVar(&defaltThread.Name, "thread.name", "default", "")
	flag.DurationVar(&defaltThread.GracefullShutdown, "thread.gracefull-shutdown", defaltThread.GracefullShutdown, "")
	flag.DurationVar(&defaltThread.Timeout, "thread.timeout", defaltThread.Timeout, "")
	flag.DurationVar(&defaltThread.Interval, "thread.interval", defaltThread.Interval, "")
	flag.DurationVar(&defaltThread.RetryIntervalMax, "thread.retry-interval-max", defaltThread.RetryIntervalMax, "")
	flag.DurationVar(&defaltThread.RetryIntervalStep, "thread.retry-interval-step", defaltThread.RetryIntervalStep, "")
	flag.BoolVar(&defaltThread.OutputToLogger, "thread.output-to-logger", defaltThread.OutputToLogger, "")

	flag.Parse()

	slogLevel := slog.LevelInfo

	if *verbose {
		slogLevel = slog.LevelDebug
	}

	if _, ok := os.LookupEnv("KUBERNETES_SERVICE_HOST"); ok {
		jsonHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slogLevel,
		})
		slog.SetDefault(slog.New(jsonHandler))
	} else {
		slog.SetLogLoggerLevel(slogLevel)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	signalChanInterrupt := make(chan os.Signal, 1)
	signal.Notify(signalChanInterrupt, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	application := internal.NewApplication()

	if len(flag.Args()) == 0 && *config == "" {
		log.Fatal("No command provided. Please specify a command to execute or provide a configuration file.")
	}

	// if config is not provided, try to load from flag args
	if *config == "" {
		slog.Info("No config file provided, using command line arguments")
		defaltThread.Command = flag.Args()
		application.Threads = []*manager.Thread{defaltThread}
	} else {
		if err := application.LoadYamlConfig(ctx, *config); err != nil {
			log.Fatalf("Failed to load YAML config: %v", err)
		}
	}

	if err := application.Init(defaltThread); err != nil {
		log.Fatal(err)
	}

	if slog.Default().Enabled(ctx, slog.LevelDebug) {
		c, _ := yaml.Marshal(application)
		fmt.Println(string(c))
	}

	go func() {
		select {
		case <-signalChanInterrupt:
			slog.Warn("Got interruption signal...")
			cancel()
		case <-ctx.Done():
		}
		<-signalChanInterrupt
		os.Exit(1)
	}()

	application.Run(ctx)

	<-ctx.Done()

	slog.Info("Gracefull shutdown", "timeout", *gracefulShutdown)
	time.Sleep(*gracefulShutdown)
}
