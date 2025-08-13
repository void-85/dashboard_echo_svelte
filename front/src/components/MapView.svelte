<script>
    import { onMount, onDestroy } from 'svelte';
    import L from 'leaflet';
    import 'leaflet/dist/leaflet.css';

    export let locations = [];

    let mapContainer;
    let map;
    let markers = new Map();

    $: if (map && locations.length > 0) {
        updateMarkers();
    }

    function initMap() {
        // Fix for Leaflet marker icons
        delete L.Icon.Default.prototype._getIconUrl;
        L.Icon.Default.mergeOptions({
            iconRetinaUrl: 'https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.7.1/images/marker-icon-2x.png',
            iconUrl: 'https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.7.1/images/marker-icon.png',
            shadowUrl: 'https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.7.1/images/marker-shadow.png',
        });

        map = L.map(mapContainer).setView([37.7749, -122.4194], 10);

        L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
            attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
        }).addTo(map);
    }

    function updateMarkers() {
        locations.forEach(location => {
            const key = location.id;
            const value = location.value;
            
            const markerOptions = {
                title: `${key}: ${value.toFixed(2)}`,
                alt: `Location ${key}`
            };

            // Create circle marker with color based on value
            const color = getColor(value);
            const radius = Math.max(5, Math.min(30, value / 50));

            if (markers.has(key)) {
                // Update existing marker
                const marker = markers.get(key);
                marker.setLatLng([location.latitude, location.longitude]);
                marker.setRadius(radius);
                marker.setStyle({ color: color });
                marker.bindPopup(`<b>Location ${key}</b><br>Value: ${value.toFixed(2)}`);
            } else {
                // Create new marker
                const marker = L.circleMarker(
                    [location.latitude, location.longitude],
                    {
                        color: color,
                        fillColor: color,
                        fillOpacity: 0.6,
                        radius: radius
                    }
                ).addTo(map);
                
                marker.bindPopup(`<b>Location ${key}</b><br>Value: ${value.toFixed(2)}`);
                markers.set(key, marker);
            }
        });
    }

    function getColor(value) {
        if (value > 700) return '#800026';
        if (value > 500) return '#BD0026';
        if (value > 300) return '#E31A1C';
        if (value > 100) return '#FC4E2A';
        return '#FED976';
    }

    onMount(() => {
        initMap();
    });

    onDestroy(() => {
        if (map) {
            map.remove();
        }
    });
</script>

<div class="map-container">
    <h3>Real-time Map</h3>
    <div bind:this={mapContainer} class="map"></div>
</div>

<style>
    .map-container {
        border: 1px solid #ddd;
        border-radius: 8px;
        padding: 16px;
        margin: 16px 0;
        background: white;
    }
    
    .map {
        height: 400px;
        width: 100%;
    }
</style>