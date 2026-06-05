from faker import Faker
import random
import json

class Coordinates:
    def __init__(self, lat, long, width = 0, height = 0):
        self.latitude = lat
        self.longitude = long
        self.width = width
        self.height = height

    def to_dict(self):
        return {
            "lat": format(self.latitude, ".6f"),
            "long": format(self.longitude, ".6f")
        }

    def get_random_coords_in_radius(self): 
        return Coordinates(
            self.latitude + random.uniform(self.width * -1.0, self.width),
            self.longitude + random.uniform(self.height * -1.0, self.height),
        )

class Job:
    def __init__(self, name, edu, work, addr, coords, prefix, title, description, skills, years):
        self.name = name
        self.education_level = edu
        self.work_mode = work
        self.address = addr
        self.coordinates = coords
        self.prefix = prefix
        self.title = title
        self.description = description
        self.skills = skills
        self.years = years

    def to_dict(self):
        return {
            "company_name": self.name,
            "required_education": self.education_level,
            "work_mode": self.work_mode,
            "address": self.address,
            "coordinates": self.coordinates.to_dict(),
            "prefix": self.prefix,
            "title": self.title,
            "description": self.description,
            "required_skills": self.skills,
            "years_of_experience": self.years,
        }

def encode_to_json(data):
    json_output = []
    for _, item in data.items():
        json_output.append(item.to_dict())

    res = json.dumps(json_output, indent=4)
    with open("output.json", "w") as file:
        file.write(res)
        file.close()

def main():
    num_of_entries = 50;
    data = {}
    fake = Faker()

    # major_city_coords = {
    #     "Sydney NSW": Coordinates(0, 1)
    # }

    locations = {}
    cities = []
    with open("location.json", "r") as file:
        json_data = file.read()
        res = json.loads(json_data)
        for location in res:
            locations[location["city"] + ", " + location["state"]] = Coordinates(
                location["lat"], 
                location["long"], 
                location["width"], 
                location["height"]
            )
            cities.append(location["city"] + ", " + location["state"])
        file.close()

    # parse the prefixes
    prefixes = []
    with open("prefixes.json", "r") as file:
        json_data = file.read()
        res = json.loads(json_data)
        for prefix in res:
            prefixes.append(prefix)
 
    # picked at random
    education_level = [
        "High School",
        "Diploma",
        "Bachelors Degree",
        "Masters Degree",
        "PhD"
    ]

    # Must match Postgres work_mode enum (see db/init/01-schema.sql)
    work_mode = [
        "On-site",
        "Remote",
        "Hybrid",
    ]

    # we will use a while loop in order to ensure there are N entries
    while len(data) < num_of_entries:
        job_company_name = fake.company()
        job_required_edu = education_level[random.randint(0, 4)]
        job_work_mode = work_mode[random.randint(0, 2)]

        city = cities[random.randint(0, len(cities) - 1)]
        job_coordinates = locations[city].get_random_coords_in_radius()

        job_address = fake.address()
        job_address = job_address.split("\n")
        job_address = job_address[0]
        job_address = job_address + ", " + city

        job_prefix = prefixes[random.randint(0, len(prefixes) - 1)]
        job_role = fake.job()
        job_title = f"{job_prefix} {job_role}".strip()
        job_description = fake.paragraph(nb_sentences=4)
        job_skills = [fake.word().capitalize() for _ in range(3)]
        job_years = random.randint(0, 10)

        data[f"{job_company_name}-{job_title}"] = Job(
            job_company_name,
            job_required_edu,
            job_work_mode,
            job_address,
            job_coordinates,
            job_prefix,
            job_title,
            job_description,
            job_skills,
            job_years,
        )

        # NOTE: business ID is from a list(json)
        # NOTE: required skills is apart of an array
        # NOTE: required education will be picked from a random

        # NOTE: every 0.1 is 1km for geocoding
        # NOTE: the lat and long does not have to be pin point accurate
        # NOTE: geocding will find the nearest to the coordinates.

        # NOTE: Use the lat and long as real working coords, but use a fake 
        # address for that location


    # encode the data into json
    encode_to_json(data)

if __name__ == "__main__":
    main()
