export type Place = {
  id: string;
  name: string;
  address: string;
  category: string;
  rating?: number;
};

export type Stop = {
  startTime: string;
  endTime: string;
  place: Place;
  notes: string;
};

export type DayPlan = {
  day: number;
  title: string;
  stops: Stop[];
};

export type Itinerary = {
  id: string;
  destination: string;
  days: number;
  interests: string[];
  plans: DayPlan[];
  createdAt: string;
};
