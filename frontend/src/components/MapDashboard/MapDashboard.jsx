// src/components/MapLibreMap.jsx
import React, { useRef, useEffect, useCallback, useMemo } from "react";
import maplibregl from "maplibre-gl";
import "maplibre-gl/dist/maplibre-gl.css";
import statesData from "./data/brazil-states.json";

export default function MapDashboard({ pumps }) {
  const mapContainerRef = useRef(null);
  const mapRef = useRef(null);
  const markersRef = useRef([]);

  const pumpsSafe = useMemo(() => {
    if (!Array.isArray(pumps) || !pumps.length) {
      return [];
    }

    const validPumps = pumps
      .filter(pump => {
        return pump.coordinates &&
               typeof pump.coordinates.X === 'number' &&
               typeof pump.coordinates.Y === 'number';
      })
      .map(pump => {
        const mappedPump = {
          id: pump.pump_code || pump.id,
          name: pump.name,
          lat: pump.coordinates.Y, // Y is latitude
          lng: pump.coordinates.X, // X is longitude
          status: pump.status === 'fault' ? 'alert' : pump.status === 'active' ? 'ok' : 'warning'
        };
        return mappedPump;
      });

    return validPumps;
  }, [pumps]);

  const addPumpMarkers = useCallback((pumpsList) => {
    const map = mapRef.current;
    if (!map) {
      return;
    }

    // remove antigos
    markersRef.current.forEach((m) => m.remove());
    markersRef.current = [];

    pumpsList.forEach((p) => {

      const el = document.createElement("div");
      el.className = `pump-marker ${p.status || "ok"}`;
      el.title = p.name;
      el.style.cssText = `
        width: 20px;
        height: 20px;
        border-radius: 50%;
        background-color: ${p.status === 'alert' ? '#ff4444' : p.status === 'ok' ? '#44ff44' : '#ffaa44'};
        border: 2px solid white;
        box-shadow: 0 2px 4px rgba(0,0,0,0.3);
        cursor: pointer;
      `;

      const popup = new maplibregl.Popup({ offset: 14 }).setHTML(`
        <div class="pump-popup">
          <strong>${p.name}</strong><br/>
          ID: ${p.id}<br/>
          Status: ${p.status || "ok"}<br/>
          Coords: [${p.lng}, ${p.lat}]<br/>
          <button id="go-${p.id}" class="popup-btn">Ver detalhes</button>
        </div>
      `);

      const marker = new maplibregl.Marker({ element: el, anchor: "bottom" })
        .setLngLat([p.lng, p.lat])
        .setPopup(popup)
        .addTo(map);

      popup.on("open", () => {
        const btn = document.getElementById(`go-${p.id}`);
        if (btn) btn.onclick = () => console.log("Ir para detalhes:", p.id);
      });

      markersRef.current.push(marker);
    });

  }, []);

  // Initialize map only once when component mounts
  useEffect(() => {
    if (!mapContainerRef.current) return;

    const map = new maplibregl.Map({
      container: mapContainerRef.current,
      style: "https://demotiles.maplibre.org/style.json",
      center: [-51.9253, -14.235],
      zoom: 4,
    });
    mapRef.current = map;

    map.addControl(new maplibregl.NavigationControl(), "top-left");

    map.on("load", () => {
      map.addSource("brazil-states", { type: "geojson", data: statesData });

      map.addLayer({
        id: "states-outline",
        type: "line",
        source: "brazil-states",
        paint: { "line-color": "#000000ff", "line-width": 0.3 },
      });
    });

    return () => {
      markersRef.current.forEach((m) => m.remove());
      markersRef.current = [];
      if (mapRef.current) {
        mapRef.current.remove();
        mapRef.current = null;
      }
    };
  }, []); // Only run once on mount

  // Update markers when pump data changes
  useEffect(() => {
    if (!mapRef.current || pumpsSafe.length === 0) return;

    if (mapRef.current.loaded()) {
      addPumpMarkers(pumpsSafe);
    } else {
      mapRef.current.once("load", () => addPumpMarkers(pumpsSafe));
    }
  }, [pumpsSafe, addPumpMarkers]);

  // Show message if no pumps with coordinates
  if (pumpsSafe.length === 0 && pumps.length > 0) {
    return (
      <div
        style={{
          width: "100%",
          height: "100vh",
          display: "flex",
          justifyContent: "center",
          alignItems: "center",
          backgroundColor: "#f5f5f5",
          color: "#666"
        }}
      >
        <p>Nenhuma bomba com coordenadas encontrada</p>
      </div>
    );
  }

  return (
    <div
      ref={mapContainerRef}
      style={{ width: "100%", height: "100vh" }}
      className="maplibre-root"
    />
  );
}
