#import "PTCatalog.h"
#import "PTJSON.h"

@implementation PTDevice

+ (instancetype)deviceWithJSON:(id)json {
    NSDictionary *d = PTDict(json);
    NSString *ID = PTStr(d[@"id"]), *name = PTStr(d[@"name"]);
    if (!ID || !name) return nil;
    PTDevice *v = [self new];
    v->_ID = ID;
    v->_name = name;
    v->_os = PTStr(d[@"os"]) ?: @"";
    v->_model = PTStr(d[@"model"]) ?: @"";
    v->_seen = PTDate(d[@"seen"]);
    return v;
}

- (PTDeviceKind)kind {
    if ([_model hasPrefix:@"iPhone"]) return PTDevicePhone;
    if ([_model hasPrefix:@"iPad"]) return PTDevicePad;
    return [_os isEqualToString:@"iOS"] ? PTDeviceIOS : PTDeviceOther;
}

@end

@implementation PTInstall

+ (instancetype)installWithJSON:(id)json {
    NSDictionary *d = PTDict(json);
    NSString *device = PTStr(d[@"device"]), *build = PTStr(d[@"build"]);
    if (!device || !DPIsBuild(build)) return nil;
    PTInstall *i = [self new];
    i->_device = device;
    i->_build = build;
    i->_at = PTDate(d[@"at"]);
    return i;
}

@end

@implementation PTPrevious

+ (instancetype)previousWithJSON:(id)json {
    NSDictionary *d = PTDict(json);
    NSString *version = PTStr(d[@"version"]), *build = PTStr(d[@"build"]);
    NSURL *install = PTURL(d[@"install"], @"itms-services");
    if (!DPIsBuild(version) || !DPIsBuild(build) || !install) return nil;
    PTPrevious *p = [self new];
    p->_version = version;
    p->_build = build;
    p->_notes = PTStr(d[@"notes"]);
    p->_published = PTDate(d[@"published"]);
    p->_install = install;
    return p;
}

@end

@implementation PTApp

+ (instancetype)appWithJSON:(id)json {
    DPRelease *r = [DPRelease releaseWithJSON:json];
    if (!r) return nil;
    NSDictionary *d = json;
    PTApp *a = [self new];
    a->_current = r;
    a->_published = PTDate(d[@"published"]);
    a->_size = [d[@"size"] isKindOfClass:[NSNumber class]] ? [d[@"size"] longLongValue] : 0;
    a->_minOS = PTStr(d[@"minOS"]);
    for (id f in PTArray(d[@"families"])) {
        if (![f isKindOfClass:[NSNumber class]]) continue;
        if ([f integerValue] == 1) a->_forPhone = YES;
        if ([f integerValue] == 2) a->_forPad = YES;
    }
    a->_icon = PTURL(d[@"icon"], nil);
    a->_profileExpires = PTDate(d[@"profileExpires"]);
    a->_previous = [PTPrevious previousWithJSON:d[@"previous"]];
    NSMutableArray *installs = [NSMutableArray array];
    for (id i in PTArray(d[@"installs"])) {
        PTInstall *x = [PTInstall installWithJSON:i];
        if (x) [installs addObject:x];
    }
    a->_installs = installs;
    return a;
}

- (PTInstall *)installOn:(NSString *)deviceID {
    if (!deviceID) return nil;
    for (PTInstall *i in _installs)
        if ([i.device isEqualToString:deviceID]) return i;
    return nil;
}

- (PTInstallState)stateOn:(NSString *)deviceID {
    PTInstall *i = [self installOn:deviceID];
    if (!i) return PTInstallUnknown;
    return DPCompareBuilds(i.build, _current.build) == NSOrderedSame ? PTInstallCurrent : PTInstallBehind;
}

@end

@implementation PTCatalog

+ (instancetype)catalogWithJSON:(id)json {
    NSDictionary *d = PTDict(json);
    if (![d[@"apps"] isKindOfClass:[NSArray class]]) return nil;
    PTCatalog *c = [self new];
    NSMutableArray *apps = [NSMutableArray array], *devices = [NSMutableArray array];
    for (id x in d[@"apps"]) {
        PTApp *a = [PTApp appWithJSON:x];
        if (a) [apps addObject:a];
    }
    for (id x in PTArray(d[@"devices"])) {
        PTDevice *v = [PTDevice deviceWithJSON:x];
        if (v) [devices addObject:v];
    }
    c->_apps = apps;
    c->_devices = devices;
    c->_device = PTStr(d[@"device"]);
    return c;
}

- (PTDevice *)deviceWithID:(NSString *)ID {
    for (PTDevice *d in _devices)
        if ([d.ID isEqualToString:ID]) return d;
    return nil;
}

- (PTApp *)appWithBundle:(NSString *)bundle {
    for (PTApp *a in _apps)
        if ([a.current.bundle isEqualToString:bundle]) return a;
    return nil;
}

- (NSArray *)updatesForThisDevice {
    NSMutableArray *out = [NSMutableArray array];
    for (PTApp *a in _apps)
        if ([a stateOn:_device] == PTInstallBehind) [out addObject:a];
    return out;
}

@end
