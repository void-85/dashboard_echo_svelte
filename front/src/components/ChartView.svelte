<script>
    import { onMount, onDestroy } from 'svelte';
    import * as d3 from 'd3';

    export let chartData = [];

    let chartContainer;
    let svg;
    let width = 600;
    let height = 300;
    let margin = { top: 20, right: 30, bottom: 40, left: 50 };

    let xScale, yScale, line, area;

    $: if (chartData.length > 0) {
        updateChart();
    }

    function initChart() {
        const svgWidth = width - margin.left - margin.right;
        const svgHeight = height - margin.top - margin.bottom;

        svg = d3.select(chartContainer)
            .append('svg')
            .attr('width', width)
            .attr('height', height);

        const g = svg.append('g')
            .attr('transform', `translate(${margin.left},${margin.top})`);

        // Scales
        xScale = d3.scaleTime()
            .range([0, svgWidth]);

        yScale = d3.scaleLinear()
            .range([svgHeight, 0]);

        // Line generator
        line = d3.line()
            .x(d => xScale(new Date(d.timestamp)))
            .y(d => yScale(d.value))
            .curve(d3.curveMonotoneX);

        // Area generator
        area = d3.area()
            .x(d => xScale(new Date(d.timestamp)))
            .y0(svgHeight)
            .y1(d => yScale(d.value))
            .curve(d3.curveMonotoneX);

        // Add axes
        g.append('g')
            .attr('class', 'x-axis')
            .attr('transform', `translate(0,${svgHeight})`);

        g.append('g')
            .attr('class', 'y-axis');

        // Add labels
        svg.append('text')
            .attr('transform', `translate(${width/2},${height - 10})`)
            .style('text-anchor', 'middle')
            .text('Time');

        svg.append('text')
            .attr('transform', 'rotate(-90)')
            .attr('y', 0)
            .attr('x', 0 - (height / 2))
            .attr('dy', '1em')
            .style('text-anchor', 'middle')
            .text('Value');
    }

    function updateChart() {
        if (!svg || chartData.length === 0) return;

        const svgWidth = width - margin.left - margin.right;
        const svgHeight = height - margin.top - margin.bottom;

        // Update scales
        const timestamps = chartData.map(d => new Date(d.timestamp));
        xScale.domain(d3.extent(timestamps));

        const values = chartData.map(d => d.value);
        yScale.domain([0, d3.max(values)]);

        const g = svg.select('g');

        // Update axes
        g.select('.x-axis')
            .transition()
            .duration(750)
            .call(d3.axisBottom(xScale).tickFormat(d3.timeFormat('%H:%M:%S')));

        g.select('.y-axis')
            .transition()
            .duration(750)
            .call(d3.axisLeft(yScale));

        // Update area
        let areaPath = g.selectAll('.area').data([chartData]);
        areaPath.enter()
            .append('path')
            .attr('class', 'area')
            .attr('fill', 'steelblue')
            .attr('opacity', 0.3)
            .merge(areaPath)
            .transition()
            .duration(750)
            .attr('d', area);

        // Update line
        let linePath = g.selectAll('.line').data([chartData]);
        linePath.enter()
            .append('path')
            .attr('class', 'line')
            .attr('fill', 'none')
            .attr('stroke', 'steelblue')
            .attr('stroke-width', 2)
            .merge(linePath)
            .transition()
            .duration(750)
            .attr('d', line);

        // Update dots
        let dots = g.selectAll('.dot').data(chartData);
        dots.enter()
            .append('circle')
            .attr('class', 'dot')
            .attr('r', 3)
            .attr('fill', 'steelblue')
            .merge(dots)
            .transition()
            .duration(750)
            .attr('cx', d => xScale(new Date(d.timestamp)))
            .attr('cy', d => yScale(d.value));

        dots.exit().remove();
    }

    onMount(() => {
        initChart();
    });

    onDestroy(() => {
        if (svg) {
            svg.remove();
        }
    });
</script>

<div class="chart-container">
    <h3>Real-time Chart</h3>
    <div bind:this={chartContainer}></div>
</div>

<style>
    .chart-container {
        border: 1px solid #ddd;
        border-radius: 8px;
        padding: 16px;
        margin: 16px 0;
        background: white;
    }
    
    .line {
        fill: none;
        stroke: steelblue;
        stroke-width: 2;
    }
    
    .area {
        fill: steelblue;
        opacity: 0.3;
    }
    
    .dot {
        fill: steelblue;
    }
</style>