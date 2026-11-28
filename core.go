package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strconv"
	"strings"
)

func parseNumbers(text string) []float64 {
	var values []float64
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.FieldsFunc(line, func(r rune) bool {
			return r == ',' || r == ';' || r == '\t' || r == ' '
		})
		for _, field := range fields {
			if value, err := strconv.ParseFloat(field, 64); err == nil {
				values = append(values, value)
			}
		}
	}
	return values
}

func parseCSV(text string) [][]float64 {
	var rows [][]float64
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, ",")
		row := make([]float64, 0, len(parts))
		ok := true
		for _, part := range parts {
			value, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
			if err != nil {
				ok = false
				break
			}
			row = append(row, value)
		}
		if ok && len(row) > 0 {
			rows = append(rows, row)
		}
	}
	return rows
}

func mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	total := 0.0
	for _, value := range values {
		total += value
	}
	return total / float64(len(values))
}

func variance(values []float64) float64 {
	if len(values) < 2 {
		return 0
	}
	m := mean(values)
	total := 0.0
	for _, value := range values {
		total += (value - m) * (value - m)
	}
	return total / float64(len(values)-1)
}

func sortedCopy(values []float64) []float64 {
	result := append([]float64(nil), values...)
	sort.Float64s(result)
	return result
}

func quantile(sorted []float64, q float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	position := q * float64(len(sorted)-1)
	lower := int(position)
	upper := lower + 1
	if upper >= len(sorted) {
		return sorted[len(sorted)-1]
	}
	fraction := position - float64(lower)
	return sorted[lower]*(1-fraction) + sorted[upper]*fraction
}

func pearson(a, b []float64) float64 {
	if len(a) != len(b) || len(a) < 2 {
		return 0
	}
	ma, mb := mean(a), mean(b)
	numerator, left, right := 0.0, 0.0, 0.0
	for i := range a {
		da, db := a[i]-ma, b[i]-mb
		numerator += da * db
		left += da * da
		right += db * db
	}
	if left == 0 || right == 0 {
		return 0
	}
	return numerator / (math.Sqrt(left) * math.Sqrt(right))
}

func round(value float64) float64 { return math.Round(value*10000) / 10000 }

func summarize(values []float64) map[string]any {
	if len(values) == 0 {
		return map[string]any{"error": "no numeric values found"}
	}
	sorted := sortedCopy(values)
	return map[string]any{
		"count": len(values), "mean": round(mean(values)),
		"median": round(quantile(sorted, 0.5)), "variance": round(variance(values)),
		"stddev": round(math.Sqrt(variance(values))),
		"min":    sorted[0], "max": sorted[len(sorted)-1],
	}
}

func quartiles(values []float64) map[string]any {
	sorted := sortedCopy(values)
	if len(sorted) == 0 {
		return map[string]any{"error": "no numeric values found"}
	}
	q1, q2, q3 := quantile(sorted, 0.25), quantile(sorted, 0.5), quantile(sorted, 0.75)
	iqr := q3 - q1
	outliers := 0
	for _, value := range values {
		if value < q1-1.5*iqr || value > q3+1.5*iqr {
			outliers++
		}
	}
	return map[string]any{"q1": round(q1), "median": round(q2), "q3": round(q3),
		"iqr": round(iqr), "outliers": outliers}
}

func histogram(values []float64) []string {
	if len(values) == 0 {
		return []string{"no data"}
	}
	sorted := sortedCopy(values)
	low, high := sorted[0], sorted[len(sorted)-1]
	bins := 10
	if high == low {
		return []string{fmt.Sprintf("%.2f | count %d", low, len(values))}
	}
	width := (high - low) / float64(bins)
	counts := make([]int, bins)
	for _, value := range values {
		index := int(math.Floor((value - low) / width))
		if index >= bins {
			index = bins - 1
		}
		if index < 0 {
			index = 0
		}
		counts[index]++
	}
	maximum := 0
	for _, count := range counts {
		if count > maximum {
			maximum = count
		}
	}
	lines := make([]string, 0, bins)
	for index, count := range counts {
		bar := strings.Repeat("#", int(math.Ceil(float64(count)*24/float64(maximum))))
		start := low + float64(index)*width
		lines = append(lines, fmt.Sprintf("%6.2f - %6.2f | %-24s %d", start, start+width, bar, count))
	}
	return lines
}

func ranks(values []float64) []float64 {
	type pair struct {
		index int
		value float64
	}
	pairs := make([]pair, len(values))
	for index, value := range values {
		pairs[index] = pair{index, value}
	}
	sort.SliceStable(pairs, func(i, j int) bool { return pairs[i].value < pairs[j].value })
	result := make([]float64, len(values))
	for position, item := range pairs {
		result[item.index] = float64(position + 1)
	}
	return result
}

func columns(rows [][]float64, first, second int) ([]float64, []float64) {
	x := make([]float64, 0, len(rows))
	y := make([]float64, 0, len(rows))
	for _, row := range rows {
		if len(row) > second {
			x = append(x, row[first])
			y = append(y, row[second])
		}
	}
	return x, y
}

func linearRegression(x, y []float64) map[string]any {
	if len(x) < 2 {
		return map[string]any{"error": "need at least two rows"}
	}
	mx, my := mean(x), mean(y)
	numerator, denominator := 0.0, 0.0
	for i := range x {
		numerator += (x[i] - mx) * (y[i] - my)
		denominator += (x[i] - mx) * (x[i] - mx)
	}
	if denominator == 0 {
		return map[string]any{"error": "x values are constant"}
	}
	slope := numerator / denominator
	r := pearson(x, y)
	return map[string]any{"slope": round(slope), "intercept": round(my - slope*mx),
		"r_squared": round(r * r)}
}

func sigmoid(value float64) float64 { return 1 / (1 + math.Exp(-value)) }

func logisticRegression(x, y []float64) map[string]any {
	if len(x) < 2 || len(x) != len(y) {
		return map[string]any{"error": "need matching x and y values"}
	}
	weight, bias := 0.0, 0.0
	count := float64(len(x))
	for epoch := 0; epoch < 600; epoch++ {
		gw, gb := 0.0, 0.0
		for i := range x {
			error := sigmoid(weight*x[i]+bias) - y[i]
			gw += error * x[i]
			gb += error
		}
		weight -= 0.15 * gw / count
		bias -= 0.15 * gb / count
	}
	correct := 0
	for i := range x {
		prediction := 0.0
		if sigmoid(weight*x[i]+bias) >= 0.5 {
			prediction = 1
		}
		if prediction == y[i] {
			correct++
		}
	}
	return map[string]any{"weight": round(weight), "bias": round(bias),
		"accuracy": round(float64(correct) / count)}
}

func pca2D(points [][2]float64) map[string]any {
	if len(points) < 2 {
		return map[string]any{"error": "need at least two points"}
	}
	var sx, sy float64
	for _, p := range points {
		sx += p[0]
		sy += p[1]
	}
	mx, my := sx/float64(len(points)), sy/float64(len(points))
	var xx, xy, yy float64
	for _, p := range points {
		dx, dy := p[0]-mx, p[1]-my
		xx += dx * dx
		xy += dx * dy
		yy += dy * dy
	}
	n := float64(len(points) - 1)
	xx, xy, yy = xx/n, xy/n, yy/n
	vx, vy := 1.0, 0.0
	for i := 0; i < 200; i++ {
		nx, ny := xx*vx+xy*vy, xy*vx+yy*vy
		length := math.Sqrt(nx*nx + ny*ny)
		if length == 0 {
			break
		}
		vx, vy = nx/length, ny/length
	}
	trace := xx + yy
	ratio := 0.0
	if trace != 0 {
		ratio = (vx*vx*xx + 2*vx*vy*xy + vy*vy*yy) / trace
	}
	return map[string]any{"vx": round(vx), "vy": round(vy),
		"explained_variance": round(ratio)}
}

func kMeans(points [][2]float64, k int) [][2]float64 {
	if len(points) == 0 || k < 1 || k > len(points) {
		return nil
	}
	centres := make([][2]float64, k)
	copy(centres, points[:k])
	for iteration := 0; iteration < 60; iteration++ {
		sums := make([][3]float64, k)
		for _, point := range points {
			best, bestDistance := 0, math.Inf(1)
			for i, centre := range centres {
				dx, dy := point[0]-centre[0], point[1]-centre[1]
				if distance := dx*dx + dy*dy; distance < bestDistance {
					best, bestDistance = i, distance
				}
			}
			sums[best][0] += point[0]
			sums[best][1] += point[1]
			sums[best][2]++
		}
		for i, sum := range sums {
			if sum[2] > 0 {
				centres[i] = [2]float64{sum[0] / sum[2], sum[1] / sum[2]}
			}
		}
	}
	return centres
}

func pointsFromCSV(text string) [][2]float64 {
	points := make([][2]float64, 0)
	for _, row := range parseCSV(text) {
		if len(row) >= 2 {
			points = append(points, [2]float64{row[0], row[1]})
		}
	}
	return points
}

func distanceMatrix(points [][2]float64) [][]float64 {
	matrix := make([][]float64, len(points))
	for i := range points {
		matrix[i] = make([]float64, len(points))
		for j := range points {
			dx, dy := points[i][0]-points[j][0], points[i][1]-points[j][1]
			matrix[i][j] = round(math.Sqrt(dx*dx + dy*dy))
		}
	}
	return matrix
}

func normalCDF(value float64) float64 { return 0.5 * (1 + math.Erf(value/math.Sqrt2)) }

func oneSampleT(values []float64, mu float64) map[string]any {
	if len(values) < 2 {
		return map[string]any{"error": "need at least two values"}
	}
	sd := math.Sqrt(variance(values))
	se := sd / math.Sqrt(float64(len(values)))
	if se == 0 {
		return map[string]any{"error": "zero variance"}
	}
	t := (mean(values) - mu) / se
	return map[string]any{"t": round(t), "df": len(values) - 1,
		"p_value": round(2 * (1 - normalCDF(math.Abs(t))))}
}

func oneWayANOVA(rows [][]float64) map[string]any {
	groups := make(map[int][]float64)
	for _, row := range rows {
		if len(row) >= 2 {
			group := int(row[0])
			groups[group] = append(groups[group], row[1])
		}
	}
	grandSum, total := 0.0, 0
	for _, values := range groups {
		for _, value := range values {
			grandSum += value
			total++
		}
	}
	if total <= len(groups) {
		return map[string]any{"error": "not enough data"}
	}
	grand := grandSum / float64(total)
	between, within := 0.0, 0.0
	for _, values := range groups {
		groupMean := mean(values)
		between += float64(len(values)) * (groupMean - grand) * (groupMean - grand)
		for _, value := range values {
			within += (value - groupMean) * (value - groupMean)
		}
	}
	dfBetween, dfWithin := float64(len(groups)-1), float64(total-len(groups))
	msWithin := within / dfWithin
	if msWithin == 0 {
		return map[string]any{"error": "zero within-group variance"}
	}
	return map[string]any{"f_statistic": round((between / dfBetween) / msWithin),
		"df_between": dfBetween, "df_within": dfWithin}
}

func chiSquare(counts []float64) map[string]any {
	if len(counts) < 2 {
		return map[string]any{"error": "need at least two categories"}
	}
	total := 0.0
	for _, count := range counts {
		total += count
	}
	if total == 0 {
		return map[string]any{"error": "all counts are zero"}
	}
	expected := total / float64(len(counts))
	statistic := 0.0
	for _, count := range counts {
		statistic += (count - expected) * (count - expected) / expected
	}
	df := float64(len(counts) - 1)
	ratio := statistic / df
	z := (math.Pow(ratio, 1.0/3.0) - (1 - 2/(9*df))) / math.Sqrt(2/(9*df))
	return map[string]any{"statistic": round(statistic), "df": df,
		"p_value": round(1 - normalCDF(z))}
}

func bootstrap(values []float64) map[string]any {
	if len(values) == 0 {
		return map[string]any{"error": "no data"}
	}
	rng := rand.New(rand.NewSource(7))
	means := make([]float64, 2000)
	for i := range means {
		total := 0.0
		for j := 0; j < len(values); j++ {
			total += values[rng.Intn(len(values))]
		}
		means[i] = total / float64(len(values))
	}
	sort.Float64s(means)
	return map[string]any{"mean": round(mean(values)),
		"lower": round(means[int(float64(len(means))*0.025)]),
		"upper": round(means[int(float64(len(means))*0.975)-1])}
}

func betaBinomial(params []float64) map[string]any {
	if len(params) < 4 {
		return map[string]any{"error": "need successes,trials,alpha,beta"}
	}
	successes, trials, alpha, beta := params[0], params[1], params[2], params[3]
	if trials <= 0 || successes < 0 || successes > trials || alpha <= 0 || beta <= 0 {
		return map[string]any{"error": "invalid parameters"}
	}
	a, b := alpha+successes, beta+trials-successes
	variance := a * b / ((a + b) * (a + b) * (a + b + 1))
	return map[string]any{"posterior_alpha": round(a), "posterior_beta": round(b),
		"posterior_mean": round(a / (a + b)), "posterior_sd": round(math.Sqrt(variance))}
}

func estimatePi(params []float64) map[string]any {
	samples := int(100000)
	seed := int64(7)
	if len(params) > 0 && params[0] > 0 {
		samples = int(params[0])
	}
	if len(params) > 1 {
		seed = int64(params[1])
	}
	rng := rand.New(rand.NewSource(seed))
	inside := 0
	for i := 0; i < samples; i++ {
		x, y := rng.Float64()*2-1, rng.Float64()*2-1
		if x*x+y*y <= 1 {
			inside++
		}
	}
	return map[string]any{"samples": samples,
		"pi_estimate": round(4 * float64(inside) / float64(samples))}
}

func categoricalEntropy(lines string) map[string]any {
	counts := make(map[string]int)
	total := 0
	for _, line := range strings.Split(lines, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			counts[line]++
			total++
		}
	}
	if total == 0 {
		return map[string]any{"error": "no labels found"}
	}
	value := 0.0
	for _, count := range counts {
		p := float64(count) / float64(total)
		value -= p * math.Log2(p)
	}
	maximum := math.Log2(float64(len(counts)))
	normalized := 0.0
	if maximum > 0 {
		normalized = value / maximum
	}
	return map[string]any{"labels": total, "categories": len(counts),
		"entropy_bits": round(value), "normalized": round(normalized)}
}

func stationary(params []float64) map[string]any {
	if len(params) < 2 {
		return map[string]any{"error": "need p01,p10"}
	}
	p01, p10 := params[0], params[1]
	if p01 < 0 || p01 > 1 || p10 < 0 || p10 > 1 {
		return map[string]any{"error": "probabilities must be in 0..1"}
	}
	state0, state1 := 0.5, 0.5
	for i := 0; i < 10000; i++ {
		next0 := state0*(1-p01) + state1*p10
		next1 := state0*p01 + state1*(1-p10)
		if math.Abs(next0-state0) < 1e-12 {
			state0, state1 = next0, next1
			break
		}
		state0, state1 = next0, next1
	}
	return map[string]any{"state_0": round(state0), "state_1": round(state1)}
}

func movingAverage(values []float64) []float64 {
	window := 3
	if len(values) < window {
		return nil
	}
	result := make([]float64, 0, len(values)-window+1)
	for start := 0; start+window <= len(values); start++ {
		total := 0.0
		for _, value := range values[start : start+window] {
			total += value
		}
		result = append(result, round(total/float64(window)))
	}
	return result
}

func trendSlope(values []float64) float64 {
	if len(values) < 2 {
		return 0
	}
	x := make([]float64, len(values))
	for i := range x {
		x[i] = float64(i)
	}
	mx, my := mean(x), mean(values)
	numerator, denominator := 0.0, 0.0
	for i, value := range values {
		numerator += (x[i] - mx) * (value - my)
		denominator += (x[i] - mx) * (x[i] - mx)
	}
	if denominator == 0 {
		return 0
	}
	return round(numerator / denominator)
}

func inverseNormal(probability float64) float64 {
	low, high := -10.0, 10.0
	for i := 0; i < 200; i++ {
		mid := (low + high) / 2
		if normalCDF(mid) < probability {
			low = mid
		} else {
			high = mid
		}
	}
	return (low + high) / 2
}

func sampleSize(params []float64) map[string]any {
	if len(params) < 3 {
		return map[string]any{"error": "need effect,alpha,power"}
	}
	effect, alpha, power := params[0], params[1], params[2]
	if effect <= 0 || alpha <= 0 || alpha >= 1 || power <= 0 || power >= 1 {
		return map[string]any{"error": "invalid parameters"}
	}
	value := 2 * math.Pow(inverseNormal(1-alpha/2)+inverseNormal(power), 2) / math.Pow(effect, 2)
	return map[string]any{"effect": effect, "alpha": alpha, "power": power,
		"sample_size_per_group": math.Ceil(value)}
}

// analyze dispatches a module id and its text input to the correct workflow.
func analyze(id string, data string) (map[string]any, error) {
	values := parseNumbers(data)
	rows := parseCSV(data)
	switch id {
	case "summary":
		return summarize(values), nil
	case "quartiles":
		return quartiles(values), nil
	case "histogram":
		return map[string]any{"bins": histogram(values)}, nil
	case "entropy":
		return categoricalEntropy(data), nil
	case "timeseries":
		return map[string]any{"slope": trendSlope(values), "moving_average": movingAverage(values)}, nil
	case "correlate":
		x, y := columns(rows, 0, 1)
		return map[string]any{"pearson_r": round(pearson(x, y)), "pairs": len(x)}, nil
	case "spearman":
		x, y := columns(rows, 0, 1)
		return map[string]any{"spearman_rho": round(pearson(ranks(x), ranks(y))), "pairs": len(x)}, nil
	case "linreg":
		x, y := columns(rows, 0, 1)
		return linearRegression(x, y), nil
	case "logreg":
		x, y := columns(rows, 0, 1)
		return logisticRegression(x, y), nil
	case "pca":
		return pca2D(pointsFromCSV(data)), nil
	case "kmeans":
		k := 2
		centres := kMeans(pointsFromCSV(data), k)
		result := make([]map[string]any, 0, len(centres))
		for _, centre := range centres {
			result = append(result, map[string]any{"x": round(centre[0]), "y": round(centre[1])})
		}
		return map[string]any{"k": k, "centres": result}, nil
	case "distances":
		return map[string]any{"matrix": distanceMatrix(pointsFromCSV(data))}, nil
	case "ttest":
		mu := 0.0
		if len(values) > 0 {
			mu = values[0]
			values = values[1:]
		}
		return oneSampleT(values, mu), nil
	case "anova":
		return oneWayANOVA(rows), nil
	case "chisq":
		return chiSquare(values), nil
	case "bootstrap":
		return bootstrap(values), nil
	case "bayes":
		return betaBinomial(values), nil
	case "montecarlo":
		return estimatePi(values), nil
	case "power":
		return sampleSize(values), nil
	case "markov":
		return stationary(values), nil
	default:
		return nil, fmt.Errorf("unknown module: %s", id)
	}
}

func toJSON(value any) string {
	encoded, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(encoded)
}
