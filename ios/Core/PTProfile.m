#import "PTProfile.h"
#import "PTJSON.h"

@implementation PTProfileDevice

+ (instancetype)deviceWithJSON:(id)json {
    NSDictionary *d = PTDict(json);
    NSString *name = PTStr(d[@"name"]), *udid = PTStr(d[@"udid"]);
    if (!name || !udid) return nil;
    PTProfileDevice *v = [self new];
    v->_name = name;
    v->_udid = udid;
    v->_model = PTStr(d[@"model"]) ?: @"";
    v->_pad = [PTStr(d[@"class"]) isEqualToString:@"IPAD"];
    v->_tailnet = PTStr(d[@"tailnet"]);
    NSMutableArray *apps = [NSMutableArray array];
    for (id b in PTArray(d[@"apps"]))
        if (PTStr(b)) [apps addObject:b];
    v->_apps = apps;
    return v;
}

@end

@implementation PTProfile

+ (instancetype)profileWithJSON:(id)json {
    NSDictionary *d = PTDict(json);
    if (![d[@"devices"] isKindOfClass:[NSArray class]]) return nil;
    PTProfile *p = [self new];
    p->_expires = PTDate(d[@"expires"]);
    p->_certExpires = PTDate(d[@"certExpires"]);
    p->_updated = PTDate(d[@"updated"]);
    NSMutableArray *devices = [NSMutableArray array];
    for (id x in d[@"devices"]) {
        PTProfileDevice *v = [PTProfileDevice deviceWithJSON:x];
        if (v) [devices addObject:v];
    }
    p->_devices = devices;
    return p;
}

- (NSDate *)runsOut {
    if (_expires && _certExpires) return [_expires earlierDate:_certExpires];
    return _expires ?: _certExpires;
}

@end
